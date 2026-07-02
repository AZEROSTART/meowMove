package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("/login", h.login)
	rg.POST("/refresh", h.refresh)
}

func (h *Handler) login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	pair, user, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"tokens": pair, "user": user})
}

func (h *Handler) refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	pair, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.Error(mw.NewUnauthorized(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"tokens": pair})
}
