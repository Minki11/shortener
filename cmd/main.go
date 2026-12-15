package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shortener/internal/cache"
	"shortener/internal/database"
	"shortener/internal/handlers"
	"shortener/internal/logger"
	"shortener/internal/middleware"
	"shortener/internal/repository"
	"shortener/internal/worker"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/time/rate"

	_ "shortener/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           URL Shortener API
// @version         0.1
// @description     Сервис для сокращения ссылок с авторизацией по JWT.
// @host            localhost:8080
// @BasePath        /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <ваш_токен>
func main() {
	logger.Init()

	// Загружаем .env, для локального использования(не docker)
	if err := godotenv.Load(); err != nil {
		log.Printf("Error .env not found: %v", err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Error DB: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("failed to close db: %v", err)
		}
	}()

	rdb := database.ConnectRedis()

	userRepo := repository.NewUserRepo(db)
	linkRepo := repository.NewRepository(db)

	clicksQuery := make(chan string, 1000)
	wg := worker.StartClicksWorkers(linkRepo, clicksQuery, 5)

	ctxRate, cancel := context.WithCancel(context.Background())
	defer cancel()
	limiter := middleware.NewIPRateLimit(ctxRate, wg, rate.Every(5*time.Second), 5)

	linkCache := cache.NewLinkCache(rdb)

	userHandler := handlers.NewUserHandler(userRepo)
	linkHandler := handlers.NewLinkHandler(linkRepo, clicksQuery, linkCache)

	//============================================
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /api/shorten", linkHandler.CreateShortLinkHandler)
	protectedMux.HandleFunc("GET /api/links", linkHandler.LinksUserHandler)
	protectedMux.HandleFunc("GET /api/profile", userHandler.ProfileHandler)
	protectedMux.HandleFunc("/", handlers.NotFoundHandler)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /redirect/{code}", linkHandler.RedirectHandler)
	mux.HandleFunc("GET /stats/{code}", linkHandler.GetStatsHandler)
	mux.Handle("POST /register", middleware.RateLimitMiddleware(limiter, http.HandlerFunc(userHandler.RegisterHandler)))
	mux.Handle("POST /login", middleware.RateLimitMiddleware(limiter, http.HandlerFunc(userHandler.LoginHandler)))
	mux.HandleFunc("POST /refresh", userHandler.RefreshHandler)
	mux.HandleFunc("POST /logout", userHandler.LogOutHandler)
	//==============
	//доп софт
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, r *http.Request) {
		httpSwagger.WrapHandler(w, r)
	})
	//==============
	mux.HandleFunc("/", handlers.NotFoundHandler)

	mux.Handle("/api/", middleware.AuthMiddleware(protectedMux))
	//============================================

	handler := middleware.RequestIDMiddleware(
		middleware.LogginMiddleware(
			middleware.MetricMiddleware(
				middleware.RecoverMiddleware(
					middleware.CorsMiddleware(mux)))))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error start server: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch

	close(clicksQuery)
	ctxRate.Done()
	wg.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("error shutdown srv %v", err)
	}
}
