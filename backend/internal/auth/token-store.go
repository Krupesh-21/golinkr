package auth

import (
	"context"
	"database/sql"
	"time"

	"github.com/Krupesh-21/golinkr/internal/db"
)

type TokenStore struct{ db *sql.DB }

// jti - JWT ID, a unique identifier for each token

func NewTokenStore() *TokenStore {
	d, _ := db.Get()
	return &TokenStore{db: d}
}

func (ts *TokenStore) BlackList(ctx context.Context, jti string, expiresAt time.Time) error {
	_, err := ts.db.ExecContext(ctx,
		`INSERT INTO blacklisted_tokens (jti, expires_at) VALUES (?, ?) ON CONFLICT(jti) DO NOTHING`,
		jti, expiresAt,
	)

	return err
}

func (ts *TokenStore) IsBlackListed(ctx context.Context, jti string) (bool, error) {
	var count int
	ts.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM blacklisted_tokens WHERE jti = ? AND expires_at > ?`,
		jti, time.Now().UTC(),
	).Scan(&count)

	return count > 0, nil
}

func (ts *TokenStore) StoreRefreshToken(ctx context.Context, jti, userID string, expiresAt time.Time) error {
	_, err := ts.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (jti, user_id, expires_at) VALUES (?, ? ?)`,
		jti, userID, expiresAt,
	)

	return err
}

func (ts *TokenStore) RevokeRefreshToken(ctx context.Context, jti string) error {
	_, err := ts.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked = true WHERE jti = ?`,
		jti,
	)

	return err
}

func (ts *TokenStore) IsValidRefresh(ctx context.Context, jti, userID string) (bool, error) {
	var exists bool
	err := ts.db.QueryRowContext(ctx,
		`SELECT 1 FROM refresh_tokens WHERE jti = ? AND user_id = ? AND expires_at > ? AND revoked = FALSE`,
		jti, userID, time.Now().UTC(),
	).Scan(&exists)

	return exists, err
}

func (ts *TokenStore) GetTokenVersion(ctx context.Context, userID string) (int, error) {
	var version int

	err := ts.db.QueryRowContext(ctx,
		`SELECT token_version FROM users where id = ?`,
		userID,
	).Scan(&version)

	return version, err
}

func (ts *TokenStore) IncrementTokenVersion(ctx context.Context, userID string) error {
	_, err := ts.db.ExecContext(ctx,
		`UPDATE user SET token_version = token_version + 1 WHERE id = ?`,
		userID,
	)

	return err
}
