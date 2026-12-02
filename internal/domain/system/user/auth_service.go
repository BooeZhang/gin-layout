package user

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gin-layout/internal/kernel/auth"
)

type AuthService struct {
	users  *UserRepository
	tokens auth.Manager
}

func NewAuthService(users *UserRepository, tokens auth.Manager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Login(ctx context.Context, account, password string) (auth.Pair, error) {
	u, found, err := s.users.FindByAccount(ctx, account)
	if err != nil {
		return auth.Pair{}, err
	}
	if !found {
		return auth.Pair{}, ErrInvalidCredentials
	}
	if !u.Enabled {
		return auth.Pair{}, ErrUserDisabled
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return auth.Pair{}, ErrInvalidCredentials
	}

	pair, err := s.tokens.Issue(u.ID, u.Account)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("issue token: %w", err)
	}

	if err := s.users.UpdateLastLogin(ctx, u.ID, time.Now()); err != nil {
		return auth.Pair{}, fmt.Errorf("update last login: %w", err)
	}

	return pair, nil
}

func (s *AuthService) Refresh(ctx context.Context, raw string) (auth.Pair, error) {
	claims, err := s.tokens.Parse(raw)
	if err != nil {
		return auth.Pair{}, err
	}
	if claims.Type != auth.TypeRefresh {
		return auth.Pair{}, auth.ErrInvalidRefreshToken
	}

	revoked, err := s.tokens.IsRevoked(ctx, raw)
	if err != nil {
		return auth.Pair{}, err
	}
	if revoked {
		return auth.Pair{}, auth.ErrTokenRevoked
	}

	if err := s.tokens.Revoke(ctx, raw, claims.UserID, claims.ExpiresAt); err != nil {
		return auth.Pair{}, err
	}

	pair, err := s.tokens.Issue(claims.UserID, claims.Subject)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("issue token: %w", err)
	}
	return pair, nil
}

func (s *AuthService) Logout(ctx context.Context) error {
	_, err := s.tokens.RevokeCurrent(ctx)
	return err
}
