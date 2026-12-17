package app

import (
	"net/http"
	"shortener/internal/middleware"
)

func Middleware(mux *http.ServeMux) http.Handler{
	handler := middleware.RequestIDMiddleware(
		middleware.LogginMiddleware(
			middleware.MetricMiddleware(
				middleware.RecoverMiddleware(
					middleware.CorsMiddleware(mux)))))
	return handler
}
