// Package logger initialises the application-wide zap logger.
//
// Call Init() once at startup; afterwards use L() anywhere in the codebase.
//
// File layout (cumulative — higher-severity records also appear in lower files):
//
//	logs/debug.log   DEBUG+  (only created when level=debug)
//	logs/info.log    INFO+
//	logs/warn.log    WARN+
//	logs/error.log   ERROR+  (always created)
//	stdout           coloured console in debug mode
package logger

import (
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config mirrors internal/config.LogConfig so the caller can pass it directly.
type Config struct {
	Dir   string `mapstructure:"dir"`
	Level string `mapstructure:"level"`
}

var global *zap.Logger = zap.NewNop()

// L returns the global zap logger. Safe to call before Init (returns Nop logger).
func L() *zap.Logger { return global }

// Init builds the zap logger with per-level file sinks and sets it as the global.
// Returns a cleanup func that flushes buffers; call it on shutdown.
func Init(cfg Config) (func(), error) {
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return func() {}, err
	}

	baseLevel := parseLevel(cfg.Level)

	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "time"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.LowercaseLevelEncoder
	jsonEnc := zapcore.NewJSONEncoder(encCfg)

	var cores []zapcore.Core
	var closers []func()

	addFileCore := func(name string, minLevel zapcore.Level) error {
		f, err := os.OpenFile(filepath.Join(cfg.Dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		closers = append(closers, func() { _ = f.Sync(); f.Close() })
		enabler := zap.LevelEnablerFunc(func(l zapcore.Level) bool { return l >= minLevel })
		cores = append(cores, zapcore.NewCore(jsonEnc, zapcore.AddSync(f), enabler))
		return nil
	}

	// debug.log — only when configured level is DEBUG
	if baseLevel <= zapcore.DebugLevel {
		if err := addFileCore("debug.log", zapcore.DebugLevel); err != nil {
			return func() {}, err
		}
	}
	if err := addFileCore("info.log", zapcore.InfoLevel); err != nil {
		return func() {}, err
	}
	if err := addFileCore("warn.log", zapcore.WarnLevel); err != nil {
		return func() {}, err
	}
	if err := addFileCore("error.log", zapcore.ErrorLevel); err != nil {
		return func() {}, err
	}

	// stdout — coloured console in debug mode only
	if baseLevel <= zapcore.DebugLevel {
		consoleCfg := zap.NewDevelopmentEncoderConfig()
		consoleCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		consoleEnc := zapcore.NewConsoleEncoder(consoleCfg)
		enabler := zap.LevelEnablerFunc(func(l zapcore.Level) bool { return l >= baseLevel })
		cores = append(cores, zapcore.NewCore(consoleEnc, zapcore.AddSync(os.Stdout), enabler))
	}

	opts := []zap.Option{zap.AddCaller()}
	if baseLevel <= zapcore.DebugLevel {
		opts = append(opts, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	global = zap.New(zapcore.NewTee(cores...), opts...)
	return func() {
		_ = global.Sync()
		for _, c := range closers {
			c()
		}
	}, nil
}

func parseLevel(s string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return zapcore.DebugLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}
