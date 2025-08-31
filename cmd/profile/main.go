package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/teambee/player-sv/cmd/config"
	"github.com/teambee/player-sv/internal/app"
	"github.com/teambee/player-sv/internal/httpserver"
	"github.com/teambee/player-sv/internal/metrics"
	"github.com/teambee/player-sv/internal/repository/mongo"
	"github.com/teambee/player-sv/internal/version"
	"github.com/teambee/player-sv/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		zap.L().Fatal("load config", zap.Error(err))
	}

	lg := logger.New(cfg.Env)
	defer lg.Sync()

	lg.Info("starting service",
		zap.String("version", version.Version),
		zap.String("commit", version.Commit),
		zap.String("env", cfg.Env),
	)

	metrics := metrics.MustStartMetrics(lg, cfg.MetricsAddr)
	defer metrics.Shutdown(context.Background())

	mongoClient, mongoDB, err := mongo.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		lg.Error("mongo connect failed", zap.Error(err))
		os.Exit(1)
	}
	defer mongoClient.Disconnect(context.Background())

	application := app.Build(lg, mongoDB, cfg)
	httpSrv := httpserver.New(lg, cfg, application)

	go func() {
		lg.Info("http listen", zap.String("addr", cfg.HTTPAddr))
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error("http server error", zap.Error(err))
			stop()
		}
	}()

	<-ctx.Done()
	lg.Info("shutdown initiated")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	lg.Info("bye 👋")
}
