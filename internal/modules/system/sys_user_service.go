package system

import (
	"context"
	"fmt"
	"slices"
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

	roleCodes, err := s.roles.getRoleCodesByUserID(ctx, u.ID)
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

	u, found, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return auth.Pair{}, err
	}
	if !found {
		return auth.Pair{}, ErrUserNotFound
	}
	if !u.Enabled {
		return auth.Pair{}, ErrUserDisabled
	}

	// 角色可能在令牌签发后变化，刷新时从数据库重新加载
	roleCodes, err := s.roles.getRoleCodesByUserID(ctx, u.ID)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("load user roles: %w", err)
	}

	if err := s.tokens.Revoke(ctx, raw, claims.UserID, claims.ExpiresAt); err != nil {
		return auth.Pair{}, err
	}

	pair, err := s.tokens.Issue(u.ID, u.Account, roleCodes)
	if err != nil {
		return auth.Pair{}, fmt.Errorf("issue token: %w", err)
	}

	return pair, nil
}

func (s *AuthService) Logout(ctx context.Context) error {
	_, err := s.tokens.RevokeCurrent(ctx)

	return err
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int64, req ChangePasswordReq) error {
	if userID <= 0 {
		return auth.ErrUnauthenticated
	}

	if len(req.NewPassword) < 6 {
		return ErrWeakPassword
	}

	if req.OldPassword == req.NewPassword {
		return ErrPasswordIdentical
	}

	u, found, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !found {
		return ErrUserNotFound
	}

	if !u.VerifyPassword(req.OldPassword) {
		return ErrInvalidCredentials
	}

	if err := u.SetPassword(req.NewPassword); err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return s.users.Update(ctx, u)
}

type UserService struct {
	db           *gorm.DB
	users        *UserRepository
	roles        *RoleService
	menus        *MenuService
	adminRole    string
	adminAccount string
}

func NewUserService(
	db *gorm.DB,
	users *UserRepository,
	roles *RoleService,
	menus *MenuService,
	adminRole, adminAccount string,
) *UserService {
	return &UserService{
		db: db, users: users, roles: roles, menus: menus,
		adminRole: adminRole, adminAccount: adminAccount,
	}
}

func (s *UserService) List(ctx context.Context, req ListUserReq) (page.Result[UserItem], error) {
	query := page.Request{Page: req.Page, PageSize: req.PageSize}
	users, total, err := s.users.List(ctx, userListQuery{
		Request:  query,
		Account:  req.Account,
		NickName: req.NickName,
		Email:    req.Email,
		Phone:    req.Phone,
		Enabled:  req.Enabled,
	})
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

	u := &SysUserRow{
		Account:  account,
		NickName: strings.TrimSpace(req.NickName),
		Email:    strings.TrimSpace(req.Email),
		Phone:    strings.TrimSpace(req.Phone),
		Avatar:   strings.TrimSpace(req.Avatar),
		Enabled:  true,
	}
	if u.NickName == "" {
		u.NickName = account
	}

	if err := u.SetPassword(req.Password); err != nil {
		return CreateUserRes{}, fmt.Errorf("hash password: %w", err)
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		users := s.users.WithTx(tx)
		if err := users.Create(ctx, u); err != nil {
			return err
		}

		return users.ReplaceRoles(ctx, u.ID, req.RoleIDs)
	}); err != nil {
		return CreateUserRes{}, err
	}

	if err := s.roles.syncUserPolicy(ctx, u); err != nil {
		_ = s.roles.clearUserPolicy(ctx, u.Account)

		return CreateUserRes{}, err
	}

	return CreateUserRes{ID: u.ID}, nil
}

func (s *UserService) Update(ctx context.Context, req UpdateUserReq) (UpdateUserRes, error) {
	u, found, err := s.users.FindByID(ctx, req.UserID)
	if err != nil {
		return UpdateUserRes{}, err
	}
	if !found {
		return UpdateUserRes{}, ErrUserNotFound
	}

	if req.NickName != nil {
		u.NickName = strings.TrimSpace(*req.NickName)
	}
	if req.Email != nil {
		u.Email = strings.TrimSpace(*req.Email)
	}
	if req.Phone != nil {
		u.Phone = strings.TrimSpace(*req.Phone)
	}
	if req.Avatar != nil {
		u.Avatar = strings.TrimSpace(*req.Avatar)
	}
	if req.Enabled != nil {
		if u.Account == s.adminAccount && !*req.Enabled {
			return UpdateUserRes{}, ErrCannotDeleteAdmin
		}
		u.Enabled = *req.Enabled
	}
	if req.Password != nil && *req.Password != "" {
		if len(*req.Password) < 6 {
			return UpdateUserRes{}, ErrWeakPassword
		}

		if err := u.SetPassword(*req.Password); err != nil {
			return UpdateUserRes{}, fmt.Errorf("hash password: %w", err)
		}
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		users := s.users.WithTx(tx)
		if err := users.Update(ctx, u); err != nil {
			return err
		}

		if req.RoleIDs != nil {
			return users.ReplaceRoles(ctx, u.ID, *req.RoleIDs)
		}

		return nil
	}); err != nil {
		return UpdateUserRes{}, err
	}
	if err := s.roles.syncUserPolicy(ctx, u); err != nil {
		_ = s.roles.clearUserPolicy(ctx, u.Account)
	
		return UpdateUserRes{}, err
	}

	return UpdateUserRes{}, nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	u, found, err := s.users.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !found {
		return ErrUserNotFound
	}

	if u.Account == s.adminAccount {
		return ErrCannotDeleteAdmin
	}

	if err := s.roles.clearUserPolicy(ctx, u.Account); err != nil {
		return err
	}

	return s.users.DeleteWithRelations(ctx, id)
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

func (s *UserService) Menus(ctx context.Context, userID int64, roleCodes []string) ([]MenuItem, error) {
	if userID == 0 {
		return nil, auth.ErrUnauthenticated
	}

	if slices.Contains(roleCodes, s.adminRole) {
		rows, err := s.menus.ListAll(ctx)
		if err != nil {
			return nil, err
		}

		return ToMenuTree(rows), nil
	}

	roleIDs, err := s.roles.EnabledRoleIDsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.menus.TreeByRoleIDs(ctx, roleIDs)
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
		roleByID[r.ID] = RoleBrief{ID: r.ID, Code: r.Code, Name: r.Name}
	}

	items := make([]UserItem, 0, len(users))
	for _, u := range users {
		item := UserItem{
			ID:          u.ID,
			Account:     u.Account,
			NickName:    u.NickName,
			Email:       u.Email,
			Phone:       u.Phone,
			Avatar:      u.Avatar,
			Enabled:     u.Enabled,
			LastLoginAt: u.LastLoginAt,
			CreatedAt:   u.CreatedAt,
			UpdatedAt:   u.UpdatedAt,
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
