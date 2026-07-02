package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/meowmove/backend/internal/activity"
	"github.com/meowmove/backend/internal/auth"
	"github.com/meowmove/backend/internal/config"
	"github.com/meowmove/backend/internal/economy"
	"github.com/meowmove/backend/internal/pet"
	"github.com/meowmove/backend/internal/progress"
	"github.com/meowmove/backend/internal/reward"
	"github.com/meowmove/backend/pkg/db"
	"github.com/meowmove/backend/pkg/event"
	mw "github.com/meowmove/backend/pkg/middleware"
)

func main() {
	cfg, err := config.Load("config/app.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	database, err := db.New(cfg.Database)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer database.Close()

	bus := event.NewBus()

	// Wire reward engine — subscribes to ActivityRecorded events
	reward.NewEngine(database, bus)

	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.Use(mw.RequestID())
	r.Use(mw.ErrorHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	// Auth (public)
	authSvc := auth.NewService(database, cfg.JWT)
	auth.NewHandler(authSvc).Register(v1.Group("/auth"))

	// All other routes require JWT
	protected := v1.Group("", mw.JWTAuth(cfg.JWT.Secret))

	activity.NewHandler(activity.NewService(database, bus)).Register(protected.Group("/activities"))
	reward.NewHandler(database).Register(protected)
	pet.NewHandler(database).Register(protected.Group("/pet"))
	ecoHandler := economy.NewHandler(database)
	ecoHandler.RegisterShop(protected.Group("/shop"))
	ecoHandler.RegisterInventory(protected.Group("/inventory"))
	progress.NewHandler(database).Register(protected.Group("/progress"))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
