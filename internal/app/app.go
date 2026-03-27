package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"url-shorting/internal/config"
	"url-shorting/internal/handlers"
	"url-shorting/internal/repository"
	"url-shorting/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	cfg *config.Config
	server *http.Server
	db     *pgxpool.Pool
}

func New(cfg *config.Config) (*App, error) {
	pool, err := newPool(cfg)
	if err != nil {
		return nil, err
	}

	urlRepo := repository.NewRepository(pool)
	urlService := service.NewURLService(urlRepo, cfg)
	handler := handlers.NewShortenerHandler(urlService)

	router := newRouter(cfg, handler)

	return &App{
		cfg: cfg,
		server: &http.Server{
			Addr:    ":" + cfg.Server.Port,
			Handler: router,
		},
		db: pool,
	}, nil
}

func (a *App) Run() {

	go func() {
		log.Printf("🚀 Server starting on port %s", a.cfg.Server.Port)

		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ Server failed: %v", err)
		}
	}()
	

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
}

func (a *App) Stop()  {
	log.Println("🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("❌ Server forced to shutdown: %v", err)
	}

	a.db.Close()

	log.Println("✅ Server exited gracefully")
}
