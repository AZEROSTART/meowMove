package task

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("", h.list)
	rg.POST("/:id/complete", h.complete)
}

func (h *Handler) list(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	tasks, err := h.svc.List(c.Request.Context(), userID)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

func (h *Handler) complete(c *gin.Context) {
	templateID := c.Param("id")
	userID := c.GetString(mw.UserIDKey)

	task, earned, err := h.svc.Complete(c.Request.Context(), userID, templateID)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			c.Error(mw.NewNotFound("task not found"))
		case errors.Is(err, ErrAlreadyCompleted):
			c.Error(mw.NewConflict("task already completed today"))
		default:
			c.Error(mw.NewInternal(err.Error()))
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task, "reward_earned": earned})
}
