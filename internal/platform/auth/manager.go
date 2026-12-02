package auth

import (
	"context"
	"time"

	contract "gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/reqctx"
)

// Manager 用户认证管理
type Manager struct {
	issuer    contract.Issuer
	blacklist contract.Blacklist
}

func NewManager(issuer contract.Issuer, blacklist contract.Blacklist) *Manager {
	return &Manager{issuer: issuer, blacklist: blacklist}
}

func (m *Manager) Issue(userID int64, subject string) (contract.Pair, error) {
	return m.issuer.Issue(userID, subject)
}

func (m *Manager) Parse(raw string) (*contract.Claims, error) {
	return m.issuer.Parse(raw)
}

func (m *Manager) IsRevoked(ctx context.Context, raw string) (bool, error) {
	return m.blacklist.Exists(ctx, raw)
}

func (m *Manager) Revoke(ctx context.Context, raw string, userID int64, expiresAt time.Time) error {
	return m.blacklist.Add(ctx, raw, userID, expiresAt)
}

func (m *Manager) RevokeCurrent(ctx context.Context) (bool, error) {
	if _, ok := reqctx.User(ctx); !ok {
		return false, contract.ErrUnauthenticated
	}
	raw, ok := reqctx.CurrentToken(ctx)
	if !ok {
		return false, contract.ErrUnauthenticated
	}
	claims, err := m.issuer.Parse(raw)
	if err != nil {
		return false, err
	}
	if err := m.Revoke(ctx, raw, claims.UserID, claims.ExpiresAt); err != nil {
		return false, err
	}
	return true, nil
}
