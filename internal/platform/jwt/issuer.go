package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"gin-layout/config"
	"gin-layout/internal/kernel/auth"
)

type claims struct {
	UserID int64
	Roles  []string `json:"roles"`
	Type   string
	jwtlib.RegisteredClaims
}

type Issuer struct {
	secret         []byte
	accessExpired  time.Duration
	refreshExpired time.Duration
}

func NewIssuer(cfg config.JWTConfig) *Issuer {
	return &Issuer{
		secret:         []byte(cfg.Secret),
		accessExpired:  time.Duration(cfg.AccessExpired) * time.Second,
		refreshExpired: time.Duration(cfg.RefreshExpired) * time.Second,
	}
}

func (i *Issuer) Issue(userID int64, subject string, roles []string) (auth.Pair, error) {
	access, err := i.sign(userID, subject, roles, auth.TypeAccess, i.accessExpired)
	if err != nil {
		return auth.Pair{}, err
	}
	refresh, err := i.sign(userID, subject, roles, auth.TypeRefresh, i.refreshExpired)
	if err != nil {
		return auth.Pair{}, err
	}
	return auth.Pair{AccessToken: access, RefreshToken: refresh}, nil
}

func (i *Issuer) Parse(raw string) (*auth.Claims, error) {
	parsed := &claims{}
	token, err := jwtlib.ParseWithClaims(raw, parsed, func(token *jwtlib.Token) (any, error) {
		if token.Method != jwtlib.SigningMethodHS256 {
			return nil, fmt.Errorf("%w: unexpected alg", auth.ErrTokenInvalid)
		}
		return i.secret, nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, normalize(err)
	}
	if !token.Valid {
		return nil, auth.ErrTokenInvalid
	}
	if parsed.ExpiresAt == nil {
		return nil, auth.ErrTokenInvalid
	}
	return &auth.Claims{
		UserID:    parsed.UserID,
		Subject:   parsed.Subject,
		Roles:     parsed.Roles,
		Type:      parsed.Type,
		ExpiresAt: parsed.ExpiresAt.Time,
	}, nil
}

func (i *Issuer) sign(userID int64, subject string, roles []string, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims{
		UserID: userID,
		Roles:  roles,
		Type:   tokenType,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
		},
	})
	return token.SignedString(i.secret)
}

func normalize(err error) error {
	switch {
	case errors.Is(err, jwtlib.ErrTokenExpired):
		return auth.ErrTokenExpired
	case errors.Is(err, jwtlib.ErrTokenNotValidYet):
		return auth.ErrTokenNotActive
	default:
		return auth.ErrTokenInvalid
	}
}
