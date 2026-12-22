package app

import (
	"net/http"
	"shortener/internal/handlers"
	"shortener/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
)

func Mux(linkHandler *handlers.LinkHandler, userHandler *handlers.UserHandler, analyticHandler *handlers.AnalyticsHandler, limiter *middleware.IPRateLimit) *http.ServeMux {
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /api/shorten", linkHandler.CreateShortLinkHandler)
	protectedMux.HandleFunc("GET /api/links", linkHandler.LinksUserHandler)
	protectedMux.HandleFunc("GET /api/profile", userHandler.ProfileHandler)
	protectedMux.HandleFunc("GET /api/links/top", analyticHandler.TopLinksHandler)
	protectedMux.HandleFunc("GET /api/links/{code}/stats/daily", analyticHandler.DailyStatsHandler)
	protectedMux.HandleFunc("GET /api/links/{code}/stats/sources", analyticHandler.SourcesHandler)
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

	mux.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir("./web"))))

	return mux
}
