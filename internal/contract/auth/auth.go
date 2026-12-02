package auth

import (
	"context"
	"strings"
	"time"

	"gin-layout/internal/contract/apperr"
)

const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

var (
	ErrInvalidAccessToken  = apperr.New(40101, "访问令牌无效或缺失")
	ErrUnauthenticated     = apperr.New(40102, "未登录或登录已过期")
	ErrTokenInvalid        = apperr.New(40103, "令牌无效")
	ErrInvalidRefreshToken = apperr.New(40104, "刷新令牌无效")
	ErrTokenExpired        = apperr.New(40105, "令牌已过期")
	ErrTokenRevoked        = apperr.New(40106, "令牌已失效")
	ErrTokenNotActive      = apperr.New(40108, "令牌尚未生效")
)

type Pair struct {
	AccessToken  string
	RefreshToken string
}

type Claims struct {
	UserID    int64
	Subject   string
	Type      string
	ExpiresAt time.Time
}

type Issuer interface {
	Issue(userID int64, subject string) (Pair, error)
	Parse(raw string) (*Claims, error)
}

type Blacklist interface {
	Exists(ctx context.Context, raw string) (bool, error)
	Add(ctx context.Context, raw string, userID int64, expiresAt time.Time) error
}

type Manager interface {
	Issuer
	IsRevoked(ctx context.Context, raw string) (bool, error)
	Revoke(ctx context.Context, raw string, userID int64, expiresAt time.Time) error
	RevokeCurrent(ctx context.Context) (bool, error)
}

func ParseBearer(header string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", ErrInvalidAccessToken
	}
	return strings.TrimPrefix(header, prefix), nil
}
