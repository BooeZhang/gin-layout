package system

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gin-layout/internal/contract/auth"
)

type AuthService struct {
	users  *UserRepository
	tokens auth.Manager
}

func NewAuthService(users *UserRepository, tokens auth.Manager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Login(ctx context.Context, req LoginReq) (TokenRes, error) {
	user, found, err := s.users.FindByAccount(ctx, req.Account)
	if err != nil {
		return TokenRes{}, err
	}
	if !found {
		return TokenRes{}, ErrInvalidCredentials
	}
	if !user.Enabled {
		return TokenRes{}, ErrUserDisabled
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		return TokenRes{}, ErrInvalidCredentials
	}

	pair, err := s.tokens.Issue(user.ID, user.Account)
	if err != nil {
		return TokenRes{}, fmt.Errorf("issue token: %w", err)
	}

	if err := s.users.UpdateLastLogin(ctx, user.ID, time.Now()); err != nil {
		return TokenRes{}, fmt.Errorf("update last login: %w", err)
	}

	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (s *AuthService) Refresh(ctx context.Context, req RefreshReq) (TokenRes, error) {
	claims, err := s.tokens.Parse(req.RefreshToken)
	if err != nil {
		return TokenRes{}, err
	}
	if claims.Type != auth.TypeRefresh {
		return TokenRes{}, auth.ErrInvalidRefreshToken
	}
	revoked, err := s.tokens.IsRevoked(ctx, req.RefreshToken)
	if err != nil {
		return TokenRes{}, err
	}
	if revoked {
		return TokenRes{}, auth.ErrTokenRevoked
	}
	if err := s.tokens.Revoke(ctx, req.RefreshToken, claims.UserID, claims.ExpiresAt); err != nil {
		return TokenRes{}, err
	}
	pair, err := s.tokens.Issue(claims.UserID, claims.Subject)
	if err != nil {
		return TokenRes{}, fmt.Errorf("issue token: %w", err)
	}
	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (s *AuthService) Logout(ctx context.Context) (LogoutRes, error) {
	if _, err := s.tokens.RevokeCurrent(ctx); err != nil {
		return LogoutRes{}, err
	}
	return LogoutRes{}, nil
}
