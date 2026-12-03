package auth

import (
	"context"
	"strings"
	"time"

	"gin-layout/internal/kernel/apperr"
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

// Pair token 对
type Pair struct {
	AccessToken  string
	RefreshToken string
}

// Claims token 兑换对象
type Claims struct {
	UserID    int64
	Subject   string
	Roles     []string
	Type      string
	ExpiresAt time.Time
}

// Issuer 生成/解析 token
type Issuer interface {
	Issue(userID int64, subject string, roles []string) (Pair, error)
	Parse(raw string) (*Claims, error)
}

// Blacklist 查询/添加 黑名单
type Blacklist interface {
	Exists(ctx context.Context, raw string) (bool, error)
	Add(ctx context.Context, raw string, userID int64, expiresAt time.Time) error
}

// Manager 身份认证管理器
type Manager interface {
	Issuer
	IsRevoked(ctx context.Context, raw string) (bool, error)
	Revoke(ctx context.Context, raw string, userID int64, expiresAt time.Time) error
	RevokeCurrent(ctx context.Context) (bool, error)
}

// ParseBearer header 头中解析 token 字符串
func ParseBearer(header string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", ErrInvalidAccessToken
	}

	return strings.TrimPrefix(header, prefix), nil
}
