package example

import "time"

// Item 是模块示例模型；生成器会把 example/Example 替换成模块名。
type Item struct {
	ID        int64     `gorm:"primaryKey"`
	Name      string    `gorm:"size:100;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Item) TableName() string { return "example_items" }

func Models() []any { return []any{&Item{}} }
