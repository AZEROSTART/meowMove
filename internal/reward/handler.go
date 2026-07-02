package reward

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	repo *Repository
}

func NewHandler(db *sql.DB) *Handler { return &Handler{repo: NewRepository(db)} }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/wallet", h.getWallet)
	rg.GET("/wallet/transactions", h.listTransactions)
}

func (h *Handler) getWallet(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	ctx := c.Request.Context()

	walletID, err := h.repo.WalletIDByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusOK, gin.H{"balance": 0, "currency": CurrencyFishTreat})
			return
		}
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	bal, err := h.repo.Balance(ctx, walletID, CurrencyFishTreat)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"wallet_id": walletID, "balance": bal, "currency": CurrencyFishTreat})
}

func (h *Handler) listTransactions(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	ctx := c.Request.Context()

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit > 100 {
		limit = 100
	}

	walletID, err := h.repo.WalletIDByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusOK, gin.H{"transactions": []any{}})
			return
		}
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	txs, err := h.repo.ListTransactions(ctx, walletID, limit, offset)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	if txs == nil {
		txs = []Transaction{}
	}
	c.JSON(http.StatusOK, gin.H{"transactions": txs})
}
