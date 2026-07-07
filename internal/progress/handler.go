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

	if period != "week" {
		c.Error(mw.NewBadRequest("unsupported period, only 'week' is supported"))
		return
	}

	// Default to current week start (Monday)
	now := time.Now().UTC()
	weekStart := mondayOf(now)

	if dateStr := c.Query("date"); dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.Error(mw.NewBadRequest("invalid date format, use YYYY-MM-DD"))
			return
		}
		weekStart = mondayOf(d.UTC())
	}

	summary, err := h.repo.WeeklySummary(c.Request.Context(), userID, weekStart)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, summary)
}

// mondayOf returns the Monday 00:00:00 UTC of the week containing t.
func mondayOf(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday → 7 so Monday is always -（weekday-1）days
	}
	return t.AddDate(0, 0, -(weekday - 1)).Truncate(24 * time.Hour)
}
