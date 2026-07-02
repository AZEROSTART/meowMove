package pet

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/meowmove/backend/internal/economy"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	svc     *Service
	ecoRepo *economy.Repository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		svc:     NewService(db),
		ecoRepo: economy.NewRepository(db),
	}
}

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("", h.get)
	rg.POST("/feed", h.feed)
	rg.POST("/play", h.play)
}

func (h *Handler) get(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	pet, err := h.svc.Get(c.Request.Context(), userID)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, pet)
}

func (h *Handler) feed(c *gin.Context) {
	h.interact(c, "feed")
}

func (h *Handler) play(c *gin.Context) {
	h.interact(c, "play")
}

func (h *Handler) interact(c *gin.Context, action string) {
	var req FeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	userID := c.GetString(mw.UserIDKey)
	ctx := c.Request.Context()

	// Consume one unit from inventory and deduct wallet
	effects, err := h.ecoRepo.ConsumeItem(ctx, userID, req.ItemKey)
	if err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}

	parsed, err := ParseEffects(effects)
	if err != nil {
		c.Error(mw.NewInternal("invalid item effects"))
		return
	}

	var pet *Pet
	if action == "feed" {
		pet, err = h.svc.Feed(ctx, userID, req.ItemKey, parsed)
	} else {
		pet, err = h.svc.Play(ctx, userID, req.ItemKey, parsed)
	}
	if err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	c.JSON(http.StatusOK, pet)
}
