package system

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/page"
)

type AuthService struct {
	users  *UserRepository
	roles  *RoleService
	tokens auth.Manager
}

func NewAuthService(users *UserRepository, roles *RoleService, tokens auth.Manager) *AuthService {
	return &AuthService{users: users, roles: roles, tokens: tokens}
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

	if !u.VerifyPassword(password) {
		return auth.Pair{}, ErrInvalidCredentials
	}

	roleCodes, err := s.roles.CodesByUserID(ctx, u.ID)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("load user roles: %w", err)
	}

	pair, err := s.tokens.Issue(u.ID, u.Account, roleCodes)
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

	pair, err := s.tokens.Issue(claims.UserID, claims.Subject, claims.Roles)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("issue token: %w", err)
	}
	return pair, nil
}

func (s *AuthService) Logout(ctx context.Context) error {
	_, err := s.tokens.RevokeCurrent(ctx)
	return err
}

type UserService struct {
	db    *gorm.DB
	users *UserRepository
	roles *RoleService
}

func NewUserService(db *gorm.DB, users *UserRepository, roles *RoleService) *UserService {
	return &UserService{db: db, users: users, roles: roles}
}

func (s *UserService) List(ctx context.Context, req ListUserReq) (page.Result[UserItem], error) {
	query := page.Request{Page: req.Page, PageSize: req.PageSize}
	users, total, err := s.users.List(ctx, userListQuery{Request: query, Account: req.Account, Enabled: req.Enabled})
	if err != nil {
		return page.Result[UserItem]{}, err
	}

	items, err := s.toItems(ctx, users)
	if err != nil {
		return page.Result[UserItem]{}, err
	}

	normalized := query.Normalize()
	return page.NewResult(items, total, normalized.Page, normalized.PageSize), nil
}

func (s *UserService) Create(ctx context.Context, req CreateUserReq) (CreateUserRes, error) {
	account := strings.TrimSpace(req.Account)
	if len(account) < 3 {
		return CreateUserRes{}, ErrInvalidAccount
	}
	if len(req.Password) < 6 {
		return CreateUserRes{}, ErrWeakPassword
	}

	existing, found, err := s.users.FindByAccount(ctx, account)
	if err != nil {
		return CreateUserRes{}, err
	}
	if found && existing != nil {
		return CreateUserRes{}, ErrAccountExists
	}

	u := &SysUserRow{Account: account, NickName: req.NickName, Enabled: true}
	if err := u.SetPassword(req.Password); err != nil {
		return CreateUserRes{}, fmt.Errorf("hash password: %w", err)
	}
	if u.NickName == "" {
		u.NickName = account
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).Create(ctx, u); err != nil {
			return err
		}
		return s.users.WithTx(tx).ReplaceRoles(ctx, u.ID, req.RoleIDs)
	}); err != nil {
		return CreateUserRes{}, err
	}

	return CreateUserRes{ID: u.ID}, nil
}

func (s *UserService) Me(ctx context.Context, userID int64) (UserItem, error) {
	if userID == 0 {
		return UserItem{}, auth.ErrUnauthenticated
	}

	row, found, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return UserItem{}, err
	}
	if !found {
		return UserItem{}, ErrUserNotFound
	}

	items, err := s.toItems(ctx, []SysUserRow{*row})
	if err != nil {
		return UserItem{}, err
	}
	return items[0], nil
}

func (s *UserService) toItems(ctx context.Context, users []SysUserRow) ([]UserItem, error) {
	ids := make([]int64, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}

	roleIDsByUser, err := s.users.RoleIDsByUserIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	allRoleIDs := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, roleIDs := range roleIDsByUser {
		for _, id := range roleIDs {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			allRoleIDs = append(allRoleIDs, id)
		}
	}

	roles, err := s.roles.FindByIDs(ctx, allRoleIDs)
	if err != nil {
		return nil, err
	}
	roleByID := make(map[int64]RoleBrief, len(roles))
	for _, r := range roles {
		roleByID[r.ID] = RoleBrief{ID: r.ID, Code: r.Code, Name: r.Name, Enabled: r.Enabled}
	}

	items := make([]UserItem, 0, len(users))
	for _, u := range users {
		item := UserItem{
			ID:          u.ID,
			Account:     u.Account,
			NickName:    u.NickName,
			Enabled:     u.Enabled,
			LastLoginAt: u.LastLoginAt,
			CreatedAt:   u.CreatedAt,
			Roles:       []RoleBrief{},
		}
		for _, roleID := range roleIDsByUser[u.ID] {
			if r, ok := roleByID[roleID]; ok {
				item.Roles = append(item.Roles, r)
			}
		}
		items = append(items, item)
	}
	return items, nil
}
