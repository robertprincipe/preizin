package shared

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWT struct{ Secret []byte }

func NewJWT(cfg *Config) *JWT {
	return &JWT{Secret: []byte(cfg.JWTSecret)}
}

type Claims struct {
	UserID      uuid.UUID `json:"uid"`
	Name        string    `json:"name,omitempty"`
	Permissions []string  `json:"permissions"`

	jwt.RegisteredClaims
}

func (r *JWT) IssueToken(us Claims) (token string, err error) {
	jti := uuid.NewString()

	claims := Claims{
		UserID:      us.UserID,
		Name:        us.Name,
		Permissions: us.Permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err = t.SignedString(r.Secret)
	return
}

func (r *JWT) ParseToken(tok string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tok, &Claims{}, func(*jwt.Token) (any, error) {
		return r.Secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	claims, ok := t.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("claims type assertion failed")
	}
	return claims, nil
}
