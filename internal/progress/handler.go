package progress

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	repo *Repository
}

func NewHandler(db *sql.DB) *Handler { return &Handler{repo: NewRepository(db)} }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/streak", h.streak)
	rg.GET("/summary", h.summary)
}

func (h *Handler) streak(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	s, err := h.repo.GetOrInitStreak(c.Request.Context(), userID)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handler) summary(c *gin.Context) {
	userID := c.GetString(mw.UserIDKey)
	period := c.DefaultQuery("period", "week")

	// Default to current week start (Monday)
	now := time.Now().UTC()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := now.AddDate(0, 0, -(weekday - 1)).Truncate(24 * time.Hour)

	if dateStr := c.Query("date"); dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.Error(mw.NewBadRequest("invalid date format, use YYYY-MM-DD"))
			return
		}
		weekStart = d.UTC().Truncate(24 * time.Hour)
	}

	_ = period // future: support "month"
	summary, err := h.repo.WeeklySummary(c.Request.Context(), userID, weekStart)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, summary)
}
