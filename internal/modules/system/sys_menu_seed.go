package system

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
)

//go:embed menu_seed.json
var menuSeedJSON []byte

type menuSeed struct {
	ID         int64  `json:"id"`
	ParentID   *int64 `json:"parentId"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Type       string `json:"type"`
	Path       string `json:"path"`
	Redirect   string `json:"redirect"`
	Component  string `json:"component"`
	Icon       string `json:"icon"`
	ActiveMenu string `json:"activeMenu"`
	Link       string `json:"link"`
	Query      string `json:"query"`
	Remark     string `json:"remark"`
	Sort       int    `json:"sort"`
	Level      int    `json:"level"`
	Hidden     bool   `json:"hidden"`
	Cache      bool   `json:"cache"`
	Affix      bool   `json:"affix"`
	Breadcrumb bool   `json:"breadcrumb"`
	AlwaysShow bool   `json:"alwaysShow"`
	External   bool   `json:"external"`
	Iframe     bool   `json:"iframe"`
	Enabled    bool   `json:"enabled"`
	Method     string `json:"method"`
	APIPath    string `json:"apiPath"`
	PermCode   string `json:"permCode"`
}

// SeedMenus 幂等写入内置菜单；已存在的 code 不会被覆盖。
func SeedMenus(ctx context.Context, db *gorm.DB) error {
	var seeds []menuSeed
	if err := json.Unmarshal(menuSeedJSON, &seeds); err != nil {
		return fmt.Errorf("decode embedded menu seed: %w", err)
	}

	repo := NewMenuRepository(db)
	idBySeedID := make(map[int64]int64, len(seeds))

	for _, seed := range seeds {
		code := seed.Code
		if code == "" {
			continue
		}

		existing, found, err := repo.FindByCode(ctx, code)
		if err != nil {
			return err
		}
		if found {
			idBySeedID[seed.ID] = existing.ID
			continue
		}

		var parentID *int64
		if seed.ParentID != nil {
			mapped, ok := idBySeedID[*seed.ParentID]
			if !ok {
				return fmt.Errorf("seed menu %s: parent %d has no seed mapping", code, *seed.ParentID)
			}
			parentID = &mapped
		}

		row := &SysMenuRow{
			ParentID:   parentID,
			Name:       seed.Name,
			Code:       optionalString(code),
			Type:       seed.Type,
			Path:       seed.Path,
			Redirect:   seed.Redirect,
			Component:  seed.Component,
			Icon:       seed.Icon,
			ActiveMenu: seed.ActiveMenu,
			Link:       seed.Link,
			Query:      seed.Query,
			Remark:     seed.Remark,
			Sort:       seed.Sort,
			Level:      seed.Level,
			Hidden:     seed.Hidden,
			Cache:      seed.Cache,
			Affix:      seed.Affix,
			Breadcrumb: seed.Breadcrumb,
			AlwaysShow: seed.AlwaysShow,
			External:   seed.External,
			Iframe:     seed.Iframe,
			Enabled:    seed.Enabled,
			Method:     seed.Method,
			APIPath:    seed.APIPath,
			PermCode:   optionalString(seed.PermCode),
		}
		if err := repo.Create(ctx, row); err != nil {
			return fmt.Errorf("seed menu %s: %w", code, err)
		}
		idBySeedID[seed.ID] = row.ID
	}
	return nil
}
