package economy

import "encoding/json"

type Item struct {
	Key         string          `json:"key"`
	CategoryKey string          `json:"category_key"`
	DisplayName string          `json:"display_name"`
	Price       int             `json:"price"`
	CurrencyKey string          `json:"currency_key"`
	Effects     json.RawMessage `json:"effects"`
	Active      bool            `json:"active"`
}

type InventoryItem struct {
	ItemKey     string          `json:"item_key"`
	DisplayName string          `json:"display_name"`
	Quantity    int             `json:"quantity"`
	Effects     json.RawMessage `json:"effects"`
}

type PurchaseRequest struct {
	ItemKey  string `json:"item_key" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1,max=99"`
}
