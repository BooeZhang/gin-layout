package token

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"gin-layout/internal/shared/reqctx"
	shared "gin-layout/internal/shared/token"
)

type manager struct {
	issuer    shared.Issuer
	blacklist shared.BlacklistRepository
}

func NewManager(issuer shared.Issuer, blacklist shared.BlacklistRepository) shared.Manager {
	return &manager{issuer: issuer, blacklist: blacklist}
}

func (m *manager) Issue(userID int64, subject string) (shared.Pair, error) {
	return m.issuer.Issue(userID, subject)
}

func (m *manager) Parse(raw string) (*shared.Claims, error) {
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
		return false, shared.ErrUnauthenticated
	}

	raw, ok := reqctx.CurrentTokenFromContext(ctx)
	if !ok {
		return false, shared.ErrUnauthenticated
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

func tokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
