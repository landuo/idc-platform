package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenLifetime = 15 * time.Minute

// AccessClaims identifies the authenticated user.
type AccessClaims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// UserID returns the numeric user identifier stored in the token subject.
func (claims AccessClaims) UserID() (uint64, error) {
	identifier, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse token subject: %w", err)
	}
	return identifier, nil
}

// TokenManager signs and validates platform access tokens.
type TokenManager struct {
	secret []byte
	now    func() time.Time
}

func NewTokenManager(secret string) (TokenManager, error) {
	if len(secret) < 32 {
		return TokenManager{}, fmt.Errorf("JWT secret must be at least 32 bytes")
	}
	return TokenManager{secret: []byte(secret), now: time.Now}, nil
}

func (manager TokenManager) IssueAccessToken(userID uint64, email string) (string, error) {
	now := manager.now()
	claims := AccessClaims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenLifetime)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(manager.secret)
}

func (manager TokenManager) ParseAccessToken(rawToken string) (AccessClaims, error) {
	claims := AccessClaims{}
	token, err := jwt.ParseWithClaims(rawToken, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected token signing method")
		}
		return manager.secret, nil
	})
	if err != nil {
		return AccessClaims{}, fmt.Errorf("parse access token: %w", err)
	}
	if !token.Valid {
		return AccessClaims{}, fmt.Errorf("invalid access token")
	}
	return claims, nil
}
