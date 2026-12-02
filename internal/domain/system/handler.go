package system

import (
	"gin-layout/internal/contract/page"
	"gin-layout/internal/contract/transport"
)

type AuthHandler struct{ svc *AuthService }

func NewAuthHandler(svc *AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

func (h *AuthHandler) Login(c transport.Context, req LoginReq) (TokenRes, error) {
	return h.svc.Login(c.Context(), req)
}

func (h *AuthHandler) Refresh(c transport.Context, req RefreshReq) (TokenRes, error) {
	return h.svc.Refresh(c.Context(), req)
}

func (h *AuthHandler) Logout(c transport.Context, _ struct{}) (LogoutRes, error) {
	return h.svc.Logout(c.Context())
}

type UserHandler struct{ svc *UserService }

func NewUserHandler(svc *UserService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) List(c transport.Context, req ListUserReq) (page.Result[UserItem], error) {
	return h.svc.List(c.Context(), req)
}

func (h *UserHandler) Create(c transport.Context, req CreateUserReq) (CreateUserRes, error) {
	return h.svc.Create(c.Context(), req)
}

func (h *UserHandler) Me(c transport.Context, _ struct{}) (UserItem, error) {
	return h.svc.Me(c.Context())
}

type RoleHandler struct{ svc *RoleService }

func NewRoleHandler(svc *RoleService) *RoleHandler { return &RoleHandler{svc: svc} }

func (h *RoleHandler) List(c transport.Context, _ struct{}) ([]RoleItem, error) {
	return h.svc.ListAll(c.Context())
}
