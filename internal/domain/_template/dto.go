package example

type CreateItemReq struct {
	Name string `json:"name" binding:"required"`
}
