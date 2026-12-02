package user

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gin-layout/internal/domain/system/role"
	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/page"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/kernel/reqctx"
)

// RoleReader 是 user 包读取角色信息所需的最小端口, 由 role.RoleRepository 实现。
type RoleReader interface {
	FindByIDs(ctx context.Context, ids []int64) ([]role.Role, error)
}

type UserService struct {
	db     *gorm.DB
	users  *UserRepository
	roles  RoleReader
	policy policy.Manager
}

func NewUserService(db *gorm.DB, users *UserRepository, roles RoleReader, policies policy.Manager) *UserService {
	return &UserService{db: db, users: users, roles: roles, policy: policies}
}

func (s *UserService) List(ctx context.Context, p ListParams) (page.Result[Item], error) {
	query := page.Request{Page: p.Page, PageSize: p.PageSize}
	users, total, err := s.users.List(ctx, userListQuery{Request: query, Account: p.Account, Enabled: p.Enabled})
	if err != nil {
		return page.Result[Item]{}, err
	}

	items, err := s.toItems(ctx, users)
	if err != nil {
		return page.Result[Item]{}, err
	}

	normalized := query.Normalize()
	return page.NewResult(items, total, normalized.Page, normalized.PageSize), nil
}

func (s *UserService) Create(ctx context.Context, p CreateParams) (int64, error) {
	account := strings.TrimSpace(p.Account)
	if len(account) < 3 {
		return 0, ErrInvalidAccount
	}
	if len(p.Password) < 6 {
		return 0, ErrWeakPassword
	}

	existing, found, err := s.users.FindByAccount(ctx, account)
	if err != nil {
		return 0, err
	}
	if found && existing != nil {
		return 0, ErrAccountExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}
	u := &User{Account: account, Password: string(hash), NickName: p.NickName, Enabled: true}
	if u.NickName == "" {
		u.NickName = account
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.users.WithTx(tx).Create(ctx, u); err != nil {
			return err
		}
		return s.users.WithTx(tx).ReplaceRoles(ctx, u.ID, p.RoleIDs)
	}); err != nil {
		return 0, err
	}

	if len(p.RoleIDs) > 0 {
		roles, err := s.roles.FindByIDs(ctx, p.RoleIDs)
		if err != nil {
			return 0, err
		}
		codes := make([]string, 0, len(roles))
		for _, r := range roles {
			codes = append(codes, r.Code)
		}
		if err := s.policy.SyncUserRoles(ctx, u.Account, codes); err != nil {
			return 0, fmt.Errorf("sync user roles: %w", err)
		}
	}

	return u.ID, nil
}

func (s *UserService) Me(ctx context.Context) (Item, error) {
	current, ok := reqctx.User(ctx)
	if !ok {
		return Item{}, auth.ErrUnauthenticated
	}

	row, found, err := s.users.FindByID(ctx, current.UserID)
	if err != nil {
		return Item{}, err
	}
	if !found {
		return Item{}, ErrUserNotFound
	}

	items, err := s.toItems(ctx, []User{*row})
	if err != nil {
		return Item{}, err
	}
	return items[0], nil
}

func (s *UserService) toItems(ctx context.Context, users []User) ([]Item, error) {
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
	roleByID := make(map[int64]role.Role, len(roles))
	for _, r := range roles {
		roleByID[r.ID] = r
	}

	items := make([]Item, 0, len(users))
	for _, u := range users {
		item := Item{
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
				item.Roles = append(item.Roles, RoleBrief{ID: r.ID, Code: r.Code, Name: r.Name})
			}
		}
		items = append(items, item)
	}
	return items, nil
}
