package initializer

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gin-layout/internal/infra/log"
	"os"
	"strings"

	"github.com/samber/lo"

	"gin-layout/config"
	"gin-layout/internal/domain/access"
	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/policy"
)

type MenuDefinition struct {
	ID         int64       `json:"id"`
	ParentID   *int64      `json:"parentId"`
	Name       string      `json:"name"`
	Code       *string     `json:"code"`
	MenuType   access.Type `json:"type"`
	Path       string      `json:"path"`
	Redirect   string      `json:"redirect"`
	Component  string      `json:"component"`
	Icon       string      `json:"icon"`
	ActiveMenu string      `json:"activeMenu"`
	Link       string      `json:"link"`
	Query      string      `json:"query"`
	Remark     string      `json:"remark"`
	Sort       int         `json:"sort"`
	Level      int         `json:"level"`
	Hidden     bool        `json:"hidden"`
	Cache      bool        `json:"cache"`
	Affix      bool        `json:"affix"`
	Breadcrumb bool        `json:"breadcrumb"`
	AlwaysShow bool        `json:"alwaysShow"`
	External   bool        `json:"external"`
	Iframe     bool        `json:"iframe"`
	Enabled    bool        `json:"enabled"`
	Method     string      `json:"method"`
	APIPath    string      `json:"apiPath"`
	PermCode   *string     `json:"permCode"`
}

type Initializer struct {
	cfg      *config.Config
	userRepo *access.UserRepository
	roleRepo *access.RoleRepository
	menuRepo *access.MenuRepository
	policies policy.Manager
	tx       *infradb.Runner
}

type Deps struct {
	Cfg      *config.Config
	Users    *access.UserRepository
	Roles    *access.RoleRepository
	Menus    *access.MenuRepository
	Policies policy.Manager
	Tx       *infradb.Runner
}

func NewInitializer(deps Deps) *Initializer {
	return &Initializer{
		cfg:      deps.Cfg,
		userRepo: deps.Users,
		roleRepo: deps.Roles,
		menuRepo: deps.Menus,
		policies: deps.Policies,
		tx:       deps.Tx,
	}
}

func (i *Initializer) Run(ctx context.Context) error {
	return i.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		if err := i.initSuperAdmin(ctx); err != nil {
			return fmt.Errorf("initialize super admin: %w", err)
		}
		if err := i.initMenu(ctx); err != nil {
			return fmt.Errorf("initialize menu: %w", err)
		}
		return nil
	})
}

func (i *Initializer) initSuperAdmin(ctx context.Context) error {
	account := cmp.Or(i.cfg.Initializer.AdminAccount, "admin")
	password := cmp.Or(i.cfg.Initializer.AdminPassword, "admin123")
	roleName := cmp.Or(i.cfg.Initializer.AdminRoleName, "超级管理员")
	roleCode := cmp.Or(i.cfg.Initializer.AdminRoleCode, "ADMIN")

	r, roleFound, err := i.roleRepo.FindByCode(ctx, roleCode)
	if err != nil {
		return err
	}
	if !roleFound {
		r = &access.Role{Name: roleName, Code: roleCode}
		if err := i.roleRepo.Create(ctx, r); err != nil {
			return err
		}
		log.Info().Str("role", roleCode).Msg("created super admin role")
	}
	if r == nil {
		return errors.New("super admin role not found")
	}

	u, userFound, err := i.userRepo.FindByAccount(ctx, account)
	if err != nil {
		return err
	}
	if !userFound {
		u = &access.SysUser{
			Account:      account,
			PasswordHash: password,
			NickName:     "超级管理员",
			Enabled:      true,
		}
		if err := u.PwdHash(); err != nil {
			return err
		}
		if err := i.userRepo.Create(ctx, u); err != nil {
			return err
		}
		log.Info().Str("account", account).Msg("created super admin user")
	}
	if u == nil {
		return errors.New("super admin user not found")
	}

	if err := i.userRepo.ReplaceUserRoles(ctx, u.ID, []int64{r.ID}); err != nil {
		return fmt.Errorf("assign super admin role: %w", err)
	}

	if err := i.policies.SyncSysUserRoles(ctx, u.Account, []string{r.Code}); err != nil {
		return fmt.Errorf("sync super admin role policy: %w", err)
	}
	return nil
}

func (i *Initializer) initMenu(ctx context.Context) error {
	menuFile := cmp.Or(i.cfg.Initializer.MenuJSON, "internal/bootstrap/initializer/menu.json")

	menus, err := i.loadMenus(menuFile)
	if err != nil {
		return err
	}

	if len(menus) == 0 {
		log.Info().Str("file", menuFile).Msg("no permission definitions found")
		return nil
	}

	data := lo.Map(menus, func(m MenuDefinition, _ int) access.Menu {
		return access.Menu{
			ID:         m.ID,
			ParentID:   m.ParentID,
			Name:       m.Name,
			Code:       optionalSeedString(m.Code),
			MenuType:   m.MenuType,
			Path:       m.Path,
			Redirect:   m.Redirect,
			Component:  m.Component,
			Icon:       m.Icon,
			ActiveMenu: m.ActiveMenu,
			Link:       m.Link,
			Query:      m.Query,
			Remark:     m.Remark,
			Sort:       m.Sort,
			Level:      m.Level,
			Hidden:     m.Hidden,
			Cache:      m.Cache,
			Affix:      m.Affix,
			Breadcrumb: m.Breadcrumb,
			AlwaysShow: m.AlwaysShow,
			External:   m.External,
			Iframe:     m.Iframe,
			Enabled:    m.Enabled,
			Method:     m.Method,
			APIPath:    m.APIPath,
			PermCode:   optionalSeedString(m.PermCode),
		}
	})

	if err := i.menuRepo.CreateAll(ctx, data); err != nil {
		return fmt.Errorf("create menus: %w", err)
	}

	log.Info().Int("count", len(menus)).Str("file", menuFile).Msg("menu definitions loaded")
	return nil
}

func (i *Initializer) loadMenus(filePath string) ([]MenuDefinition, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read menu json file: %w", err)
	}

	var menus []MenuDefinition
	if err := json.Unmarshal(content, &menus); err != nil {
		return nil, fmt.Errorf("parse menu json file: %w", err)
	}
	return menus, nil
}

func optionalSeedString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
