package system

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/page"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/kernel/reqctx"
)


type UserHandler struct {
	users    *UserService
	auth     *AuthService
	policies policy.Manager
}

func NewUserHandler(users *UserService, authSvc *AuthService, policies policy.Manager) *UserHandler {
	return &UserHandler{users: users, auth: authSvc, policies: policies}
}

func (h *UserHandler) Login(c *gin.Context, req LoginReq) (TokenRes, error) {
	pair, err := h.auth.Login(c.Request.Context(), req.Account, req.Password)
	if err != nil {
		return TokenRes{}, err
	}

	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (h *UserHandler) Refresh(c *gin.Context, req RefreshReq) (TokenRes, error) {
	pair, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		return TokenRes{}, err
	}

	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (h *UserHandler) Logout(c *gin.Context, _ struct{}) (LogoutRes, error) {
	return LogoutRes{}, h.auth.Logout(c.Request.Context())
}

func (h *UserHandler) ChangePassword(c *gin.Context, req ChangePasswordReq) (struct{}, error) {
	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return struct{}{}, auth.ErrUnauthenticated
	}

	return struct{}{}, h.auth.ChangePassword(c.Request.Context(), current.UserID, req)
}

func (h *UserHandler) List(c *gin.Context, req ListUserReq) (page.Result[UserItem], error) {
	return h.users.List(c.Request.Context(), req)
}

func (h *UserHandler) Create(c *gin.Context, req CreateUserReq) (CreateUserRes, error) {
	return h.users.Create(c.Request.Context(), req)
}

func (h *UserHandler) Update(c *gin.Context, req UpdateUserReq) (UpdateUserRes, error) {
	userID, err := parseUserID(c)
	if err != nil {
		return UpdateUserRes{}, err
	}
	req.UserID = userID

	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return UpdateUserRes{}, auth.ErrUnauthenticated
	}

	canManage := h.allowed(c, "/api/v1/users/:id", "PUT")
	if current.UserID != userID {
		if !canManage {
			return UpdateUserRes{}, policy.ErrPermissionDenied
		}
	} else if !canManage {
		// 自助修改资料时不允许改角色和启用状态，避免权限提升
		req.RoleIDs = nil
		req.Enabled = nil
	}

	return h.users.Update(c.Request.Context(), req)
}

func (h *UserHandler) Delete(c *gin.Context, _ struct{}) (DeleteUserRes, error) {
	userID, err := parseUserID(c)
	if err != nil {
		return DeleteUserRes{}, err
	}

	return DeleteUserRes{}, h.users.Delete(c.Request.Context(), userID)
}

func (h *UserHandler) Me(c *gin.Context, _ struct{}) (UserItem, error) {
	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return UserItem{}, auth.ErrUnauthenticated
	}

	return h.users.Me(c.Request.Context(), current.UserID)
}

func (h *UserHandler) Menus(c *gin.Context, _ struct{}) ([]MenuItem, error) {
	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return nil, auth.ErrUnauthenticated
	}

	return h.users.Menus(c.Request.Context(), current.UserID, current.Roles)
}

func (h *UserHandler) allowed(c *gin.Context, path, method string) bool {
	if h.policies == nil {
		return false
	}

	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return false
	}

	ok, err := h.policies.Enforce(current.Account, path, method)

	return err == nil && ok
}

func parseUserID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidUserID
	}

	return id, nil
}
