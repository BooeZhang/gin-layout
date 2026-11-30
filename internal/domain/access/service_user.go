package access

import (
	"context"
	"fmt"
	"gin-layout/internal/infra/log"
	"time"

	"github.com/samber/lo"

	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/page"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/reqctx"
	"gin-layout/internal/shared/token"
)

type UserService struct {
	AdminPolicy

	tx *infradb.Runner

	tokens      token.Manager
	sysUserRepo UserStore
	policy      policy.Manager
	roles       RoleFinder
	menus       MenuFinder
}

type UserDeps struct {
	Admin  AdminPolicy
	Tx     *infradb.Runner
	Tokens token.Manager
	Users  UserStore
	Policy policy.Manager
	Roles  RoleFinder
	Menus  MenuFinder
}

func NewUserService(deps UserDeps) *UserService {
	return &UserService{
		AdminPolicy: deps.Admin,
		tx:          deps.Tx,
		tokens:      deps.Tokens,
		sysUserRepo: deps.Users,
		policy:      deps.Policy,
		roles:       deps.Roles,
		menus:       deps.Menus,
	}
}

func (s *UserService) Login(ctx context.Context, req LoginReq) (*LoginRes, error) {
	log.Ctx(ctx).Debug().Any("input", req).Msg("login attempt")

	u, found, err := s.sysUserRepo.FindByAccount(ctx, req.Account)
	if err != nil {
		return nil, fmt.Errorf("find login user: %w", err)
	}
	if !found {
		return nil, fmt.Errorf("login: %w", ErrInvalidCredentials)
	}

	if !u.Enabled {
		return nil, ErrUserDisabled
	}

	if !u.ComparePassword(req.Password) {
		return nil, ErrInvalidCredentials
	}

	tokens, err := s.tokens.Issue(u.ID, u.Account)
	if err != nil {
		return nil, fmt.Errorf("issue token (userID=%d): %w", u.ID, err)
	}

	_ = s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.sysUserRepo.UpdateLastLogin(ctx, u.ID, time.Now())
	})

	return &LoginRes{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

func (s *UserService) Logout(ctx context.Context, _ LogoutReq) (*LogoutRes, error) {
	if _, err := s.tokens.RevokeCurrent(ctx); err != nil {
		return nil, err
	}
	return &LogoutRes{}, nil
}

func (s *UserService) RefreshToken(ctx context.Context, req RefreshTokenReq) (*RefreshTokenRes, error) {
	log.Ctx(ctx).Debug().Any("input", req).Msg("refresh token")

	claims, err := s.tokens.Parse(req.RefreshToken)
	if err != nil {
		return nil, err
	}
	if claims.Type != token.TypeRefresh {
		return nil, token.ErrInvalidRefreshToken
	}

	revoked, err := s.tokens.IsRevoked(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	if revoked {
		return nil, token.ErrTokenRevoked
	}

	if err := s.tokens.Revoke(ctx, req.RefreshToken, claims.UserID, claims.ExpiresAt); err != nil {
		return nil, err
	}

	tokens, err := s.tokens.Issue(claims.UserID, claims.Subject)
	if err != nil {
		return nil, err
	}

	return &RefreshTokenRes{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

func (s *UserService) List(ctx context.Context, in ListUserReq) (res page.Result[UserItem], err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("user list")

	q := userListQuery{
		Request:  in.Request,
		Account:  in.Account,
		NickName: in.NickName,
		Email:    in.Email,
		Phone:    in.Phone,
		Enabled:  in.Enabled,
	}

	result, total, err := s.sysUserRepo.List(ctx, q)
	if err != nil {
		return res, err
	}

	roles, err := s.roleBriefs(ctx, result)
	if err != nil {
		return res, err
	}

	items := lo.Map(result, func(item SysUser, _ int) UserItem {
		return s.toUserItem(item, roles)
	})

	return page.NewResult(items, total, q.Request.Page, q.Request.PageSize), nil
}

func (s *UserService) Create(ctx context.Context, in CreateUserReq) (res CreateUserRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("creating user")

	existing, found, err := s.sysUserRepo.FindByAccount(ctx, in.Account)
	if err != nil {
		return res, err
	}
	if found && existing != nil {
		return res, ErrAccountExists
	}

	u := &SysUser{
		Account:      in.Account,
		PasswordHash: in.Password,
		NickName:     in.NickName,
		Email:        in.Email,
		Phone:        in.Phone,
		Enabled:      true,
	}
	if err := u.PwdHash(); err != nil {
		return res, fmt.Errorf("hash password for %s: %w", in.Account, err)
	}
	if len(u.NickName) == 0 {
		u.NickName = in.Account
	}

	var created SysUser
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		if err := s.sysUserRepo.Create(ctx, u); err != nil {
			return err
		}
		created = *u
		if len(in.RoleIDs) > 0 {
			return s.sysUserRepo.ReplaceUserRoles(ctx, u.ID, in.RoleIDs)
		}
		return nil
	}); err != nil {
		return res, err
	}

	if len(in.RoleIDs) > 0 {
		if err := s.policy.SyncSysUserRolesByIDs(ctx, created.Account, in.RoleIDs); err != nil {
			return res, fmt.Errorf("sync user roles (account=%s): %w", created.Account, err)
		}
	}

	return CreateUserRes{ID: created.ID}, nil
}

func (s *UserService) GetDetails(ctx context.Context) (res UserItem, err error) {
	currUser, ok := reqctx.CurrentUserFromContext(ctx)
	if !ok {
		return res, token.ErrUnauthenticated
	}
	user, found, err := s.sysUserRepo.FindByIDWithRoles(ctx, currUser.UserID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, ErrUserNotFound
	}
	roles, err := s.roleBriefs(ctx, []SysUser{*user})
	if err != nil {
		return res, err
	}
	return s.toUserItem(*user, roles), nil
}

func (s *UserService) Update(ctx context.Context, in UpdateUserReq) (res UpdateUserRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("update user")

	current, found, err := s.sysUserRepo.FindByID(ctx, in.UserID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, ErrUserNotFound
	}

	if in.NickName != nil {
		current.NickName = *in.NickName
	}

	if in.Password != nil {
		current.PasswordHash = *in.Password
		if err := current.PwdHash(); err != nil {
			return res, fmt.Errorf("hash password for %s: %w", current.Account, err)
		}
	}
	if in.Email != nil {
		current.Email = *in.Email
	}
	if in.Phone != nil {
		current.Phone = *in.Phone
	}
	if in.Avatar != nil {
		current.Avatar = *in.Avatar
	}
	if in.Enabled != nil {
		current.Enabled = *in.Enabled
	}
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		if err := s.sysUserRepo.Update(ctx, current); err != nil {
			return err
		}
		if len(in.RoleIDs) > 0 {
			return s.sysUserRepo.ReplaceUserRoles(ctx, current.ID, in.RoleIDs)
		}
		return nil
	}); err != nil {
		return res, err
	}

	if len(in.RoleIDs) > 0 {
		if err := s.policy.SyncSysUserRolesByIDs(ctx, current.Account, in.RoleIDs); err != nil {
			return res, fmt.Errorf("sync user roles (account=%s): %w", current.Account, err)
		}
	}

	return res, nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	log.Ctx(ctx).Debug().Int64("id", id).Msg("deleting user")

	u, found, err := s.sysUserRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	if s.IsAdmin(u.Account) {
		return ErrCannotDeleteAdmin
	}

	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.sysUserRepo.Delete(ctx, id)
	}); err != nil {
		return fmt.Errorf("DeleteUser (id=%d): %w", id, err)
	}
	return nil
}

func (s *UserService) GetCurrentUserMenus(ctx context.Context) ([]MenuItem, error) {
	currUser, ok := reqctx.CurrentUserFromContext(ctx)
	if !ok {
		return nil, token.ErrUnauthenticated
	}

	if s.IsAdmin(currUser.Account) {
		rows, err := s.menus.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		return s.menus.ToMenuTree(rows), nil
	}

	roleIDs, err := s.roles.ListEnabledRoleIDsForUser(ctx, currUser.UserID)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []MenuItem{}, nil
	}

	rows, err := s.menus.ListEnabledByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	return s.menus.ToMenuTree(rows), nil
}

func (s *UserService) roleBriefs(ctx context.Context, users []SysUser) (map[int64]RoleBrief, error) {
	ids := make([]int64, 0)
	seen := make(map[int64]struct{})
	for _, u := range users {
		for _, id := range u.RoleIDs {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return map[int64]RoleBrief{}, nil
	}

	roles, err := s.roles.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]RoleBrief, len(roles))
	for _, r := range roles {
		out[r.ID] = RoleBrief{ID: r.ID, Name: r.Name, Code: r.Code}
	}
	return out, nil
}

func (s *UserService) toUserItem(u SysUser, roles map[int64]RoleBrief) UserItem {
	return UserItem{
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
		Roles: lo.Map(u.RoleIDs, func(roleID int64, _ int) RoleBrief {
			if role, ok := roles[roleID]; ok {
				return role
			}
			return RoleBrief{ID: roleID}
		}),
	}
}
