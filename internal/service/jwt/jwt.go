package jwt

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/urfave/cli/v3"
)

type Jwt struct {
	ctx             context.Context
	accessSecret    string
	refreshSecret   string
	accessExpireMin int
	refreshExpireHr int
}

type Claims struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	IsAdmin   bool   `json:"is_admin"`
	TwoFactor bool   `json:"two_factor"`
	jwt.RegisteredClaims
}

type TokenBlacklist struct {
	mu      sync.RWMutex
	tokens  map[string]time.Time
	cleanup *time.Timer
}

var blacklist = &TokenBlacklist{
	tokens: make(map[string]time.Time),
}

func (b *TokenBlacklist) Add(token string, expiresAt time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens[token] = expiresAt
	if b.cleanup == nil || !b.cleanup.Stop() {
		return
	}
	b.scheduleCleanup()
}

func (b *TokenBlacklist) IsBlacklisted(token string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if exp, ok := b.tokens[token]; ok {
		return !time.Now().After(exp)
	}
	return false
}

func (b *TokenBlacklist) scheduleCleanup() {
	b.cleanup = time.AfterFunc(time.Hour, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		now := time.Now()
		for token, exp := range b.tokens {
			if now.After(exp) {
				delete(b.tokens, token)
			}
		}
	})
}

func New(ctx context.Context, cmd *cli.Command) *Jwt {
	return &Jwt{
		ctx:             ctx,
		accessSecret:    cmd.String("access-secret"),
		refreshSecret:   cmd.String("refresh-secret"),
		accessExpireMin: cmd.Int("access-expire"),
		refreshExpireHr: cmd.Int("refresh-expire"),
	}
}

func (j *Jwt) GetAccessExpiresAt() int64 {
	return jwt.NewNumericDate(time.Now().Add(time.Duration(j.accessExpireMin) * time.Minute)).Unix()
}

func (j *Jwt) GetRefreshExpiresAt() int64 {
	return jwt.NewNumericDate(time.Now().Add(time.Duration(j.refreshExpireHr) * time.Hour)).Unix()
}

func (j *Jwt) GenerateAccessToken(userID int64, username string, isAdmin bool, twoFactor bool) (string, error) {
	if j.accessSecret == "" {
		return "", errors.New("access token secret key is not configured")
	}

	claims := &Claims{
		UserID:    userID,
		Username:  username,
		IsAdmin:   isAdmin,
		TwoFactor: twoFactor,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.accessExpireMin) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.accessSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *Jwt) GenerateRefreshToken(userID int64, username string, isAdmin bool, twoFactor bool) (string, error) {
	if j.refreshSecret == "" {
		return "", errors.New("refresh token secret key is not configured")
	}

	claims := &Claims{
		UserID:    userID,
		Username:  username,
		IsAdmin:   isAdmin,
		TwoFactor: twoFactor,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.refreshExpireHr) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.refreshSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *Jwt) GenerateTokenPair(userID int64, username string, isAdmin bool, twoFactor bool) (accessToken, refreshToken string, err error) {
	accessToken, err = j.GenerateAccessToken(userID, username, isAdmin, twoFactor)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = j.GenerateRefreshToken(userID, username, isAdmin, twoFactor)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (j *Jwt) ParseAccessToken(tokenString string) (*Claims, error) {
	if j.accessSecret == "" {
		return nil, errors.New("access token secret key is not configured")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.accessSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid access token")
}

func (j *Jwt) ParseRefreshToken(tokenString string) (*Claims, error) {
	if j.refreshSecret == "" {
		return nil, errors.New("refresh token secret key is not configured")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.refreshSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid refresh token")
}

func (j *Jwt) GetTokenExpiration(tokenString string) (time.Time, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.accessSecret), nil
	})
	if err != nil {
		return time.Time{}, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.ExpiresAt.Time, nil
	}

	return time.Time{}, errors.New("invalid token")
}

func (j *Jwt) DisableToken(token string) error {
	exp, err := j.GetTokenExpiration(token)
	if err != nil {
		return err
	}
	blacklist.Add(token, exp)
	return nil
}

func (j *Jwt) IsTokenDisabled(token string) bool {
	return blacklist.IsBlacklisted(token)
}
