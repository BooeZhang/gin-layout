package token

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"gin-layout/internal/shared/apperror"
	"gin-layout/internal/shared/reqctx"
)

const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

// 认证失败，供中间件和认证流程共用。后两位区分客户端动作：
// 40105 过期 → 静默刷新；40103 无效 / 40106 已吊销 → 登出；
// 40107（见 sysuser 包）密码错误 → 停在登录页。
var (
	ErrInvalidAccessToken  = apperror.New(40101, "访问令牌无效或缺失")
	ErrUnauthenticated     = apperror.New(40102, "未登录或登录已过期")
	ErrTokenInvalid        = apperror.New(40103, "令牌无效")
	ErrInvalidRefreshToken = apperror.New(40104, "刷新令牌无效")
	ErrTokenExpired        = apperror.New(40105, "令牌已过期")
	ErrTokenRevoked        = apperror.New(40106, "令牌已失效")
	ErrTokenNotActive      = apperror.New(40108, "令牌尚未生效")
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

type BlacklistRepository interface {
	Exists(ctx context.Context, tokenHash string) (bool, error)
	Add(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) error
}

type Manager interface {
	Issuer
	IsRevoked(ctx context.Context, raw string) (bool, error)
	Revoke(ctx context.Context, raw string, userID int64, expiresAt time.Time) error
	RevokeCurrent(ctx context.Context) (bool, error)
}

func ParseBearer(authHeader string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return "", ErrInvalidAccessToken
	}
	return strings.TrimPrefix(authHeader, prefix), nil
}

func tokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type manager struct {
	issuer    Issuer
	blacklist BlacklistRepository
}

func NewManager(issuer Issuer, blacklist BlacklistRepository) Manager {
	return &manager{issuer: issuer, blacklist: blacklist}
}

func (m *manager) Issue(userID int64, subject string) (Pair, error) {
	return m.issuer.Issue(userID, subject)
}

func (m *manager) Parse(raw string) (*Claims, error) {
	return m.issuer.Parse(raw)
}

func (m *manager) IsRevoked(ctx context.Context, raw string) (bool, error) {
	return m.blacklist.Exists(ctx, tokenHash(raw))
}

func (m *manager) Revoke(ctx context.Context, raw string, userID int64, expiresAt time.Time) error {
	return m.blacklist.Add(ctx, tokenHash(raw), userID, expiresAt)
}

func (m *manager) RevokeCurrent(ctx context.Context) (bool, error) {
	user, ok := reqctx.CurrentUserFromContext(ctx)
	if !ok {
		return false, ErrUnauthenticated
	}

	raw, ok := reqctx.CurrentTokenFromContext(ctx)
	if !ok {
		return false, ErrUnauthenticated
	}

	claims, err := m.issuer.Parse(raw)
	if err != nil {
		return false, err
	}

	if err := m.Revoke(ctx, raw, user.UserID, claims.ExpiresAt); err != nil {
		return false, err
	}
	return true, nil
}
