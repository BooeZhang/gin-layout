package user

import (
	"github.com/gin-gonic/gin"

	domainuser "gin-layout/internal/domain/system/user"
	"gin-layout/internal/kernel/page"
)

type AuthHandler struct{ svc *domainuser.AuthService }

func NewAuthHandler(svc *domainuser.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

func (h *AuthHandler) Login(c *gin.Context, req LoginReq) (TokenRes, error) {
	pair, err := h.svc.Login(c.Request.Context(), req.Account, req.Password)
	if err != nil {
		return TokenRes{}, err
	}
	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (h *AuthHandler) Refresh(c *gin.Context, req RefreshReq) (TokenRes, error) {
	pair, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		return TokenRes{}, err
	}
	return TokenRes{AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken}, nil
}

func (h *AuthHandler) Logout(c *gin.Context, _ struct{}) (LogoutRes, error) {
	return LogoutRes{}, h.svc.Logout(c.Request.Context())
}

type UserHandler struct{ svc *domainuser.UserService }

func NewUserHandler(svc *domainuser.UserService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) List(c *gin.Context, req ListUserReq) (page.Result[UserItem], error) {
	result, err := h.svc.List(c.Request.Context(), domainuser.ListParams{
		Page:     req.Page,
		PageSize: req.PageSize,
		Account:  req.Account,
		Enabled:  req.Enabled,
	})
	if err != nil {
		return page.Result[UserItem]{}, err
	}

	items := make([]UserItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, fromDomain(item))
	}
	return page.NewResult(items, result.Total, result.Page, result.PageSize), nil
}

func (h *UserHandler) Create(c *gin.Context, req CreateUserReq) (CreateUserRes, error) {
	id, err := h.svc.Create(c.Request.Context(), domainuser.CreateParams{
		Account:  req.Account,
		Password: req.Password,
		NickName: req.NickName,
		RoleIDs:  req.RoleIDs,
	})
	if err != nil {
		return CreateUserRes{}, err
	}
	return CreateUserRes{ID: id}, nil
}

func (h *UserHandler) Me(c *gin.Context, _ struct{}) (UserItem, error) {
	item, err := h.svc.Me(c.Request.Context())
	if err != nil {
		return UserItem{}, err
	}
	return fromDomain(item), nil
}
