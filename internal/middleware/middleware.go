package middleware

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"shortener/internal/contextkeys"
	"shortener/internal/auth"
	"shortener/internal/handlers"
	"strconv"
	"strings"
	"time"

	"shortener/internal/metrics"

	"github.com/google/uuid"
)

func isValidRequestID(id string) bool {
	if len(id) < 16 || len(id) > 64 {
		return false
	}
	for _, c := range id {
		//(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || (c == '-')
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if !isValidRequestID(reqID) {
			reqID = uuid.New().String()
		}

		ctx := context.WithValue(r.Context(), contextkeys.RequestIDKey, reqID)
		w.Header().Set("X-Request-ID", reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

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
		//log.Printf("[%s] %s - %d - %v", r.Method, r.URL.Path, res.status, dur)

		var reqID string
		if val, ok := r.Context().Value(contextkeys.RequestIDKey).(string); ok {
			reqID = val
		}

		attrs := []any{
			slog.String("request_id", reqID),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", res.status),
			slog.String("duration", dur.String()),
		}

		if userID, ok := r.Context().Value(contextkeys.UserIDKey).(int); ok {
			attrs = append(attrs, slog.Int("user_id", userID))
		}

		if res.status >= 500 {
			slog.Error("HTTP Request", attrs...)
		} else if res.status >= 400 {
			slog.Warn("HTTP Request", attrs...)
		} else {
			slog.Info("HTTP Request", attrs...)
		}

		// Альтернатива
		//level := slog.LevelInfo
		//if res.status >= 500 {
		//	level = slog.LevelError
		//} else if res.status >= 400 {
		//	level = slog.LevelWarn
		//}
		//slog.Log(r.Context(), level, "HTTP Request", attrs...)

	})
}

func MetricMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &ResponseWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		dur := time.Since(start).Seconds()

		path := r.Pattern
		if path == "" {
			path = r.URL.Path
		}

		metrics.HttpRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(rec.status)).Inc()
		metrics.HttpRequestDuration.WithLabelValues(r.Method, path).Observe(dur)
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
