package economy

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	repo *Repository
}

func NewHandler(db *sql.DB) *Handler { return &Handler{repo: NewRepository(db)} }

func (h *Handler) RegisterShop(rg *gin.RouterGroup) {
	rg.GET("/items", h.listItems)
	rg.POST("/purchase", h.purchase)
}

func (h *Handler) RegisterInventory(rg *gin.RouterGroup) {
	rg.GET("", h.listInventory)
}

func (h *Handler) listItems(c *gin.Context) {
	items, err := h.repo.ListItems(c.Request.Context())
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	if items == nil {
		items = []Item{}
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) purchase(c *gin.Context) {
	var req PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	userID := c.GetString(mw.UserIDKey)
	ctx := c.Request.Context()

	item, err := h.repo.GetItem(ctx, req.ItemKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.Error(mw.NewNotFound("item not found"))
		} else {
			c.Error(mw.NewInternal(err.Error()))
		}
		return
	}
	if !item.Active {
		c.Error(mw.NewNotFound("item not available"))
		return
	}

	walletID, err := h.repo.WalletIDByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.Error(mw.NewBadRequest("wallet not found, please upload some activity first"))
		} else {
			c.Error(mw.NewInternal(err.Error()))
		}
		return
	}

	if err := h.repo.Purchase(ctx, userID, walletID, item.Key, item.CurrencyKey, item.Price, req.Quantity); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "purchased", "item_key": item.Key, "quantity": req.Quantity})
}

func (h *Handler) listInventory(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	inv, err := h.repo.ListInventory(c.Request.Context(), userID)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	if inv == nil {
		inv = []InventoryItem{}
	}
	c.JSON(http.StatusOK, gin.H{"inventory": inv})
}
