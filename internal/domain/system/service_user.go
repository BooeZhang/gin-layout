package system

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/page"
	"gin-layout/internal/contract/policy"
	"gin-layout/internal/contract/reqctx"
)

type UserService struct {
	db     *gorm.DB
	users  *UserRepository
	roles  *RoleRepository
	policy policy.Manager
}

func NewUserService(db *gorm.DB, users *UserRepository, roles *RoleRepository, policies policy.Manager) *UserService {
	return &UserService{db: db, users: users, roles: roles, policy: policies}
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

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return CreateUserRes{}, fmt.Errorf("hash password: %w", err)
	}
	user := &User{Account: account, Password: string(hash), NickName: req.NickName, Enabled: true}
	if user.NickName == "" {
		user.NickName = account
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).Create(ctx, user); err != nil {
			return err
		}
		return s.users.WithTx(tx).ReplaceRoles(ctx, user.ID, req.RoleIDs)
	}); err != nil {
		return CreateUserRes{}, err
	}

	if len(req.RoleIDs) > 0 {
		roles, err := s.roles.FindByIDs(ctx, req.RoleIDs)
		if err != nil {
			return CreateUserRes{}, err
		}
		codes := make([]string, 0, len(roles))
		for _, role := range roles {
			codes = append(codes, role.Code)
		}
		if err := s.policy.SyncUserRoles(ctx, user.Account, codes); err != nil {
			return CreateUserRes{}, fmt.Errorf("sync user roles: %w", err)
		}
	}
	return CreateUserRes{ID: user.ID}, nil
}

func (s *UserService) Me(ctx context.Context) (UserItem, error) {
	user, ok := reqctx.User(ctx)
	if !ok {
		return UserItem{}, auth.ErrUnauthenticated
	}
	row, found, err := s.users.FindByID(ctx, user.UserID)
	if err != nil {
		return UserItem{}, err
	}
	if !found {
		return UserItem{}, ErrUserNotFound
	}
	items, err := s.toItems(ctx, []User{*row})
	if err != nil {
		return UserItem{}, err
	}
	return items[0], nil
}

func (s *UserService) toItems(ctx context.Context, users []User) ([]UserItem, error) {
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
	roleByID := make(map[int64]Role, len(roles))
	for _, role := range roles {
		roleByID[role.ID] = role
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
			if role, ok := roleByID[roleID]; ok {
				item.Roles = append(item.Roles, RoleBrief{ID: role.ID, Code: role.Code, Name: role.Name})
			}
		}
		items = append(items, item)
	}
	return items, nil
}
