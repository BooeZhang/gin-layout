package system

import (
	"encoding/json"
	"fmt"
)

// NullableID 区分“未提交”与显式 null，用于把子菜单移动到根节点。
type NullableID struct {
	Set   bool
	Value *int64
}

func (n *NullableID) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}

	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("decode id: %w", err)
	}
	n.Value = &value
	return nil
}

type CreateMenuReq struct {
	ParentID   *int64 `json:"parent_id"`
	Name       string `json:"name" binding:"required"`
	Code       string `json:"code" binding:"required"`
	Type       string `json:"type" binding:"required"`
	Path       string `json:"path"`
	Redirect   string `json:"redirect"`
	Component  string `json:"component"`
	Icon       string `json:"icon"`
	ActiveMenu string `json:"active_menu"`
	Link       string `json:"link"`
	Query      string `json:"query"`
	Remark     string `json:"remark"`
	Sort       int    `json:"sort"`
	Level      int    `json:"level"`
	Hidden     *bool  `json:"hidden"`
	Cache      *bool  `json:"cache"`
	Affix      *bool  `json:"affix"`
	Breadcrumb *bool  `json:"breadcrumb"`
	AlwaysShow *bool  `json:"always_show"`
	External   *bool  `json:"external"`
	Iframe     *bool  `json:"iframe"`
	Enabled    *bool  `json:"enabled"`
	Method     string `json:"method"`
	APIPath    string `json:"apiPath"`
	PermCode   string `json:"permCode"`
}

type CreateMenuRes struct {
	ID int64 `json:"id"`
}

type UpdateMenuReq struct {
	MenuID     int64      `json:"-"`
	ParentID   NullableID `json:"parent_id"`
	Name       *string    `json:"name"`
	Type       *string    `json:"type"`
	Path       *string    `json:"path"`
	Redirect   *string    `json:"redirect"`
	Component  *string    `json:"component"`
	Icon       *string    `json:"icon"`
	ActiveMenu *string    `json:"active_menu"`
	Link       *string    `json:"link"`
	Query      *string    `json:"query"`
	Remark     *string    `json:"remark"`
	Sort       *int       `json:"sort"`
	Level      *int       `json:"level"`
	Hidden     *bool      `json:"hidden"`
	Cache      *bool      `json:"cache"`
	Affix      *bool      `json:"affix"`
	Breadcrumb *bool      `json:"breadcrumb"`
	AlwaysShow *bool      `json:"always_show"`
	External   *bool      `json:"external"`
	Iframe     *bool      `json:"iframe"`
	Enabled    *bool      `json:"enabled"`
	Method     *string    `json:"method"`
	APIPath    *string    `json:"apiPath"`
	PermCode   *string    `json:"permCode"`
}

type UpdateMenuRes struct{}

type MenuItem struct {
	ID         int64      `json:"id"`
	ParentID   *int64     `json:"parentId"`
	Name       string     `json:"name"`
	Code       string     `json:"code"`
	Type       string     `json:"type"`
	Path       string     `json:"path"`
	Redirect   string     `json:"redirect"`
	Component  string     `json:"component"`
	Icon       string     `json:"icon"`
	ActiveMenu string     `json:"activeMenu"`
	Link       string     `json:"link"`
	Query      string     `json:"query"`
	Remark     string     `json:"remark"`
	Sort       int        `json:"sort"`
	Level      int        `json:"level"`
	Hidden     bool       `json:"hidden"`
	Cache      bool       `json:"cache"`
	Affix      bool       `json:"affix"`
	Breadcrumb bool       `json:"breadcrumb"`
	AlwaysShow bool       `json:"alwaysShow"`
	External   bool       `json:"external"`
	Iframe     bool       `json:"iframe"`
	Enabled    bool       `json:"enabled"`
	Method     string     `json:"method"`
	APIPath    string     `json:"apiPath"`
	PermCode   string     `json:"permCode"`
	Children   []MenuItem `json:"children,omitempty"`
}
