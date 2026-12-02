package example

import (
	"time"

	domainexample "gin-layout/internal/domain/example"
)

type CreateItemReq struct {
	Name string `json:"name" binding:"required"`
}

type Item struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func fromDomain(item domainexample.Item) Item {
	return Item{ID: item.ID, Name: item.Name, CreatedAt: item.CreatedAt}
}
