package middleware

import (
	"context"
	"log"
	"net/http"
	"shortener/contextkeys"
	"shortener/internal/auth"
	"shortener/internal/handlers"
	"strings"
	"time"
)

type ResponseWriter struct {
	http.ResponseWriter
	status int
}

func (r *ResponseWriter) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(r.status)
}

func LogginMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		res := &ResponseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(res, r)
		dur := time.Since(start)
		log.Printf("[%s] %s - %d - %v", r.Method, r.URL.Path, res.status, dur)
	})
}

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC error %v", err)
				handlers.WriteError(w, "error internal server", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			handlers.WriteError(w, "Error authorization", http.StatusUnauthorized)
			return
		}

		path := strings.Split(authHeader, " ")
		if path[0] != "Bearer" || len(path) != 2 || path[1] == "" {
			handlers.WriteError(w, "Error format authorization", http.StatusUnauthorized)
			return
		}

		userID, err := auth.ParseToken(path[1])
		if err != nil {
			handlers.WriteError(w, "Error invalied token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), contextkeys.UserIDKey, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
