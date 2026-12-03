package example

import "time"

type CreateItemReq struct {
	Name string `json:"name" binding:"required"`
}

type ItemRes struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func fromItem(item Item) ItemRes {
	return ItemRes{ID: item.ID, Name: item.Name, CreatedAt: item.CreatedAt}
}
