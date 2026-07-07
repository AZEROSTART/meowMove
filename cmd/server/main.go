package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/meowmove/backend/internal/activity"
	"github.com/meowmove/backend/internal/auth"
	"github.com/meowmove/backend/internal/config"
	"github.com/meowmove/backend/internal/economy"
	"github.com/meowmove/backend/internal/pet"
	"github.com/meowmove/backend/internal/progress"
	"github.com/meowmove/backend/internal/reward"
	"github.com/meowmove/backend/internal/task"
	"github.com/meowmove/backend/pkg/db"
	"github.com/meowmove/backend/pkg/event"
	"github.com/meowmove/backend/pkg/logger"
	mw "github.com/meowmove/backend/pkg/middleware"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load("config/app.yaml")
	if err != nil {
		// logger not yet initialised — fall back to stdlib stderr
		log.Fatalf("load config: %v", err)
	}

	cleanup, err := logger.Init(logger.Config(cfg.Log))
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer cleanup()

	l := logger.L()

	database, err := db.New(cfg.Database)
	if err != nil {
		l.Fatal("connect db", zap.Error(err))
	}
	defer database.Close()

	bus := event.NewBus()

	// Wire reward engine — subscribes to ActivityRecorded events
	reward.NewEngine(database, bus)

	gin.SetMode(cfg.Server.Mode)

	// Route Gin's HTTP access log to logs/access.log
	gin.DefaultWriter = openAccessLog(l, cfg.Log.Dir, cfg.Server.Mode)

	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger())
	r.Use(mw.RequestID())
	r.Use(mw.ErrorHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	authSvc := auth.NewService(database, cfg.JWT)
	auth.NewHandler(authSvc).Register(v1.Group("/auth"))

	protected := v1.Group("", mw.JWTAuth(cfg.JWT.Secret))

	activity.NewHandler(activity.NewService(database, bus)).Register(protected.Group("/activities"))
	reward.NewHandler(database).Register(protected)
	pet.NewHandler(database).Register(protected.Group("/pet"))
	ecoHandler := economy.NewHandler(database)
	ecoHandler.RegisterShop(protected.Group("/shop"))
	ecoHandler.RegisterInventory(protected.Group("/inventory"))
	progress.NewHandler(database).Register(protected.Group("/progress"))
	task.NewHandler(task.NewService(database)).Register(protected.Group("/tasks"))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	l.Info("server starting", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		l.Fatal("server stopped", zap.Error(err))
	}
}

// openAccessLog returns a writer for Gin's access log.
// In debug mode it tees to stdout; in release mode it writes only to file.
func openAccessLog(l *zap.Logger, dir, mode string) io.Writer {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		l.Warn("cannot create log dir for access log", zap.Error(err))
		return os.Stdout
	}
	f, err := os.OpenFile(filepath.Join(dir, "access.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		l.Warn("cannot open access.log", zap.Error(err))
		return os.Stdout
	}
	if mode == "debug" {
		return io.MultiWriter(os.Stdout, f)
	}
	return f
}
