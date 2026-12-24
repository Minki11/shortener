package app

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shortener/internal/cache"
	"shortener/internal/handlers"
	"shortener/internal/middleware"
	"shortener/internal/models"
	"shortener/internal/repository"
	"shortener/internal/worker"
	"sync"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type Api struct {
	srv           *http.Server
	wg            *sync.WaitGroup
	clicksQuery   chan models.ClickEvent
	ctxRateCancel func()
}

func New(db *sql.DB, rdb *redis.Client) *Api {
	port := os.Getenv("PORT")
	if port == "" {
	    port = "8080"
	}
	userRepo := repository.NewUserRepo(db)
	linkRepo := repository.NewRepository(db)

	clicksQuery := make(chan models.ClickEvent, 1000)
	wg := worker.StartClicksWorkers(linkRepo, clicksQuery, 5)

	ctxRate, cancel := context.WithCancel(context.Background())
	limiter := middleware.NewIPRateLimit(ctxRate, wg, rate.Every(5*time.Second), 5)

	linkCache := cache.NewLinkCache(rdb)

	userHandler := handlers.NewUserHandler(userRepo)
	linkHandler := handlers.NewLinkHandler(linkRepo, clicksQuery, linkCache)
	analyticHandler := handlers.NewAnalyticsHandler(linkRepo)

	mux := Mux(linkHandler, userHandler, analyticHandler, limiter)

	handler := Middleware(mux)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	return &Api{
		srv:           srv,
		clicksQuery:   clicksQuery,
		ctxRateCancel: cancel,
		wg:            wg,
	}
}

func (u *Api) Run() {
	go func() {
		if err := u.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error start server: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch

	close(u.clicksQuery)
	u.ctxRateCancel()
	u.wg.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := u.srv.Shutdown(ctx); err != nil {
		log.Fatalf("error shutdown srv %v", err)
	}
}
