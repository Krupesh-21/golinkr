package shortener

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Krupesh-21/golinkr/internal/db"
	"github.com/Krupesh-21/golinkr/pkg/encoding"
)

var (
	ErrCollision = errors.New("short code collision - retry")
)

type Service struct {
	db *sql.DB
}

type Stats struct {
	ShortCode   string  `json:"short_code"`
	OriginalURL string  `json:"original_url"`
	ClickCount  int64   `json:"click_count"`
	CreatedAt   string  `json:"created_at"`
	ExpiresAt   *string `json:"expires_at,omitempty"`
	LastVisited *string `json:"last_visited,omitempty"`
}

func NewService() (*Service, error) {
	database, err := db.Get()
	if err != nil {
		return nil, fmt.Errorf("cannot get db: %w", err)
	}
	return &Service{db: database}, nil
}

func GenerateShortCode(id uint64, length int) string {
	code := encoding.EncodeUint64(id)

	// disabling padding for now
	// if len(code) < length {
	// 	code = strings.Repeat("0", length-len(code)) + code
	// } else if len(code) > length {
	// 	code = code[:length]
	// }

	return code
}

func (s *Service) Shorten(ctx context.Context, originalURL string, ttlDays int) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// Atomically increment counter
	var newID uint64
	err = tx.QueryRowContext(ctx,
		`UPDATE counters SET value = value + 1 WHERE name = 'link_id' RETURNING value`,
	).Scan(&newID)
	if err != nil {
		return "", fmt.Errorf("increment counter: %w", err)
	}

	shortCode := GenerateShortCode(newID, 7)

	_, err = tx.ExecContext(ctx,
		`INSERT INTO links (short_code, original_url, expires_at)
		VALUES (?, ?, ?)`,
		shortCode, originalURL,
		time.Now().AddDate(0, 0, ttlDays),
	)

	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			// Very rare collision – could retry with different salt, but unlikely
			return "", ErrCollision
		}
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return shortCode, nil
}

func (s *Service) GetLink(ctx context.Context, code string) (string, error) {
	var originalURL string
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin: tx: %w", err)
	}

	defer tx.Rollback()

	err = tx.QueryRowContext(ctx,
		`SELECT original_url from links where short_code = ?`, code,
	).Scan(&originalURL)

	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("lookup short_code: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE links
     SET click_count = click_count + 1,
         last_visited = CURRENT_TIMESTAMP
     WHERE short_code = ?`,
		code,
	)

	if err != nil {
		return "", fmt.Errorf("increment click: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	return originalURL, nil
}

func (s *Service) DeleteExpired(ctx context.Context) (int64, error) {
	var totalDeleted int64

	for {
		select {
		case <-ctx.Done():
			return totalDeleted, ctx.Err()
		default:
		}

		rows, err := s.db.QueryContext(ctx,
			`SELECT rowid FROM links
			 WHERE expires_at IS NOT NULL
			 AND expires_at < CURRENT_TIMESTAMP
			 LIMIT 1000`,
		)

		if err != nil {
			return totalDeleted, fmt.Errorf("deleted expired batch: %w", err)
		}

		var rowIDs []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return totalDeleted, err
			}
			rowIDs = append(rowIDs, id)
		}
		rows.Close()

		if len(rowIDs) == 0 {
			break
		}

		placeholders := strings.Repeat(",?", len(rowIDs)-1)
		query := fmt.Sprintf("DELETE FROM links WHERE rowid IN (?%s)", placeholders)
		args := make([]interface{}, len(rowIDs))
		for i, v := range rowIDs {
			args[i] = v
		}

		res, err := s.db.ExecContext(ctx, query, args...)
		if err != nil {
			return totalDeleted, fmt.Errorf("delete by rowid: %w", err)
		}

		deleted, err := res.RowsAffected()
		if err != nil {
			return totalDeleted, fmt.Errorf("rows affected: %w", err)
		}

		totalDeleted += deleted

		// if deleted == 0 {
		// 	break
		// }

		time.Sleep(50 * time.Millisecond)
	}

	if totalDeleted > 0 {
		log.Printf("Deleted %d expired links", totalDeleted)
	}

	return totalDeleted, nil
}

func (s *Service) GetStats(ctx context.Context, code string) (*Stats, error) {
	var st Stats
	var expires sql.NullString
	var lastVisited sql.NullString

	err := s.db.QueryRowContext(ctx,
		`SELECT
			short_code,
			original_url,
			click_count,
			created_at,
			expires_at,
			last_visited
		FROM links
		WHERE short_code = ?`, code,
	).Scan(&st.ShortCode, &st.OriginalURL, &st.ClickCount, &st.CreatedAt, &expires, &lastVisited)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("query stats: %w", err)
	}

	if expires.Valid {
		st.ExpiresAt = &expires.String
	}
	if lastVisited.Valid {
		st.LastVisited = &lastVisited.String
	}

	return &st, nil
}

func (s *Service) GetAllLinks(ctx context.Context)([]Stats, error){
	var links []Stats

	rows, err := s.db.QueryContext(ctx,
		`SELECT
			short_code,
			original_url,
			click_count,
			created_at,
			expires_at,
			last_visited 
		FROM links`,
	)

	if err !=nil{
		log.Fatal(err)
	}

	defer rows.Close()


	for rows.Next(){
		var l Stats
		err := rows.Scan(&l.ShortCode,&l.OriginalURL, &l.ClickCount, &l.CreatedAt, &l.ExpiresAt, &l.LastVisited)

		if err !=nil{
			log.Fatal(err)
		}

		links = append(links, l)
	}

	if err := rows.Err(); err != nil {
        return nil, err
    }

	return links,nil
}