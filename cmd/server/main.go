package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"corp_secured_network_stand/internal/config"
	"corp_secured_network_stand/internal/handlers"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	"corp_secured_network_stand/internal/services/auth"
	xraysvc "corp_secured_network_stand/internal/services/xray"
	"corp_secured_network_stand/migrations"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		logger.Error("pgxpool.New", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := waitPing(pool, 30*time.Second); err != nil {
		logger.Error("postgres ping failed", "err", err)
		os.Exit(1)
	}

	if err := applyMigrations(cfg.DatabaseURL, logger); err != nil {
		logger.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	queries := db.New(pool)

	seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := services.Seed(seedCtx, queries, logger); err != nil {
		seedCancel()
		logger.Error("seed failed", "err", err)
		os.Exit(1)
	}
	seedCancel()

	jwtSvc := auth.NewJWTService(cfg.JWTSecret, cfg.JWTTTL)
	auditor := services.NewAuditor(queries, logger)

	xrayCfg := xraysvc.NewConfigManager(cfg.XrayConfigPath, logger)
	xrayReload := xraysvc.NewReloader(cfg.XrayDockerSock, cfg.XrayContainerName, logger)
	serverPort, _ := strconv.Atoi(cfg.XrayServerPort)
	if serverPort == 0 {
		serverPort = 8443
	}
	xraySvc := xraysvc.New(queries, xrayCfg, xrayReload, xraysvc.URLParams{
		ServerHost: cfg.XrayServerHost,
		ServerPort: serverPort,
		PublicKey:  cfg.XrayRealityPublicKey,
		SNI:        cfg.XraySNI,
		ShortID:    cfg.XrayShortID,
		Flow:       "xtls-rprx-vision",
	}, auditor, logger)

	app := fiber.New(fiber.Config{
		AppName:      "corp_secured_network_stand",
		ErrorHandler: handlers.ErrorHandler(logger),
	})
	app.Use(recover.New())
	app.Use(middleware.Cors())
	app.Use(middleware.RequestLogger(logger))

	handlers.SetupRoutes(app, handlers.Deps{
		Queries: queries,
		JWT:     jwtSvc,
		Auditor: auditor,
		Xray:    xraySvc,
	})

	go func() {
		if err := app.Listen(":8080"); err != nil && !errors.Is(err, fiber.ErrServiceUnavailable) {
			logger.Error("fiber.Listen", "err", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	logger.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Error("shutdown", "err", err)
	}
}

func waitPing(pool *pgxpool.Pool, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := pool.Ping(ctx)
		cancel()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return err
		}
		time.Sleep(1 * time.Second)
	}
}

func applyMigrations(url string, logger *slog.Logger) error {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return err
	}
	hasSQL := false
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			hasSQL = true
			break
		}
	}
	if !hasSQL {
		logger.Info("migrations: directory is empty, skipping")
		return nil
	}

	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	goose.SetLogger(&gooseLogger{logger: logger})
	return goose.Up(sqlDB, ".")
}

type gooseLogger struct {
	logger *slog.Logger
}

func (g *gooseLogger) Fatalf(format string, v ...interface{}) {
	g.logger.Error("goose", "msg", fmt.Sprintf(format, v...))
	os.Exit(1)
}

func (g *gooseLogger) Printf(format string, v ...interface{}) {
	g.logger.Info("goose", "msg", strings.TrimRight(fmt.Sprintf(format, v...), "\n"))
}
