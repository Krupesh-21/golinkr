package auth

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/Krupesh-21/golinkr/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	issuer        string
	store         *TokenStore
}

func NewJWTService() (*JWTService, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("config error:", err)
	}
	accessSecret := []byte(cfg.JWTAccessSecret)
	refreshSecret := []byte(cfg.JWTRefreshSecret)

	if len(accessSecret) < 32 || len(refreshSecret) < 32 {
		return nil, errors.New("JWT Secrets too weak")
	}

	return &JWTService{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		accessTTL:     cfg.AccessTokenTTL,
		refreshTTL:    cfg.RefreshTokenTTL,
		issuer:        cfg.Issuer,
		store:         NewTokenStore(),
	}, nil
}

func (s *JWTService) GenerateTokenPair(ctx context.Context, userID, email string) (accessToken string, refreshJTI string, err error) {
	version, _ := s.store.GetTokenVersion(ctx, userID)

	accessClaims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			ID:        uuid.NewString(),
		},
		UserID:       userID,
		Email:        email,
		TokenVersion: version,
		TokenType:    AccessTokenType,
	}
	accessToken, _ = jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(s.accessSecret)

	refreshJTI = uuid.NewString()
	_ = s.store.StoreRefreshToken(ctx, refreshJTI, userID, time.Now().Add(s.refreshTTL))

	return accessToken, refreshJTI, nil
}

func (s *JWTService) ValidateAccessToken(ctx context.Context, tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(T *jwt.Token) (interface{}, error) {
		return s.accessSecret, nil
	})

	if err != nil {
		return nil, err
	}

	claims := token.Claims.(*CustomClaims)

	if !token.Valid || claims.TokenType != AccessTokenType {
		return nil, errors.New("Invalid token")
	}

	if black, _ := s.store.IsBlackListed(ctx, claims.ID); black {
		return nil, errors.New("Revoked")
	}

	if version, _ := s.store.GetTokenVersion(ctx, claims.ID); version != claims.TokenVersion {
		return nil, errors.New("Revoked")
	}

	return claims, nil
}
