package system

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/page"
	"gin-layout/internal/kernel/reqctx"
)

type UserHandler struct {
	users *UserService
	auth  *AuthService
}

func NewUserHandler(users *UserService, auth *AuthService) *UserHandler {
	return &UserHandler{users: users, auth: auth}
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

func (h *UserHandler) List(c *gin.Context, req ListUserReq) (page.Result[UserItem], error) {
	return h.users.List(c.Request.Context(), req)
}

func (h *UserHandler) Create(c *gin.Context, req CreateUserReq) (CreateUserRes, error) {
	return h.users.Create(c.Request.Context(), req)
}

func (h *UserHandler) Me(c *gin.Context, _ struct{}) (UserItem, error) {
	current, ok := reqctx.User(c.Request.Context())
	if !ok {
		return UserItem{}, auth.ErrUnauthenticated
	}
	return h.users.Me(c.Request.Context(), current.UserID)
}
