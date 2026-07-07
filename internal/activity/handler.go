package activity

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	mw "github.com/meowmove/backend/pkg/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.POST("", h.upload)
	rg.GET("", h.list)
}

func (h *Handler) upload(c *gin.Context) {
	var req UploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	userID := c.GetString(mw.UserIDKey)
	records, err := h.svc.Upload(c.Request.Context(), userID, req.Records)
	if err != nil {
		c.Error(mw.NewBadRequest(err.Error()))
		return
	}
	if records == nil {
		records = []*Record{}
	}
	c.JSON(http.StatusCreated, gin.H{"saved": len(records), "records": records})
}

func (h *Handler) list(c *gin.Context) {
	dateStr := c.DefaultQuery("date", time.Now().UTC().Format("2006-01-02"))
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.Error(mw.NewBadRequest("invalid date format, use YYYY-MM-DD"))
		return
	}
	userID := c.GetString(mw.UserIDKey)
	records, err := h.svc.ListByDate(c.Request.Context(), userID, date)
	if err != nil {
		c.Error(mw.NewInternal(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"records": records})
}
