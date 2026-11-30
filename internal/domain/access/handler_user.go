package access

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"

	"gin-layout/internal/shared/page"
)

type UserHandler struct {
	svc *UserService
}

func NewUserHandler(svc *UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Login(c *gin.Context, req LoginReq) (*LoginRes, error) {
	return h.svc.Login(c.Request.Context(), req)
}

func (h *UserHandler) RefreshToken(c *gin.Context, req RefreshTokenReq) (*RefreshTokenRes, error) {
	return h.svc.RefreshToken(c.Request.Context(), req)
}

func (h *UserHandler) Logout(c *gin.Context, req LogoutReq) (*LogoutRes, error) {
	return h.svc.Logout(c.Request.Context(), req)
}

func (h *UserHandler) List(c *gin.Context, req ListUserReq) (page.Result[UserItem], error) {
	return h.svc.List(c.Request.Context(), req)
}

func (h *UserHandler) Create(c *gin.Context, req CreateUserReq) (CreateUserRes, error) {
	return h.svc.Create(c.Request.Context(), req)
}

func (h *UserHandler) GetDetails(c *gin.Context, _ struct{}) (UserItem, error) {
	return h.svc.GetDetails(c.Request.Context())
}

func (h *UserHandler) Update(c *gin.Context, req UpdateUserReq) (UpdateUserRes, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return UpdateUserRes{}, ErrInvalidUserID
	}
	req.UserID = id
	return h.svc.Update(c.Request.Context(), req)
}

func (h *UserHandler) Delete(c *gin.Context, _ struct{}) (struct{}, error) {
	id := cast.ToInt64(c.Param("id"))
	if id == 0 {
		return struct{}{}, ErrInvalidUserID
	}
	return struct{}{}, h.svc.Delete(c.Request.Context(), id)
}

func (h *UserHandler) GetMenus(c *gin.Context, _ struct{}) ([]MenuItem, error) {
	return h.svc.GetCurrentUserMenus(c.Request.Context())
}
