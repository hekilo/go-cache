package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	api "github.com/vlad/go-cache/internal/api/handler"
	"github.com/vlad/go-cache/internal/api/middleware"
	"github.com/vlad/go-cache/internal/config"
	"github.com/vlad/go-cache/internal/lru"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig()

	if err != nil {
		slog.Error(err.Error())
		return
	}

	cache := lru.NewShardedCache(cfg.Cache.ShardCount, cfg.Cache.CacheCapacity)
	cache.StartClearTimer(ctx, cfg.Cache.ClearInterval)

	handler := api.NewHandler(cache)
	h := handler.InitRoutes()

	srv := &http.Server{
		Addr:    cfg.Server.Port,
		Handler: middleware.Logging(h),
	}

	go func() {
		slog.Info("Сервер успешно запущен", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Ошибка запуска сервера", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	sig := <-quit
	slog.Info("Получен сигнал завершения работы", "signal", sig.String())

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.Server.Timeout)
	defer shutdownCancel()

	slog.Info("Завершение работы HTTP-сервера...")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Ошибка при принудительной остановке сервера", "err", err)
	} else {
		slog.Info("HTTP-сервер успешно остановлен")
	}

}
