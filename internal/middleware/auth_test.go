package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"shortener/internal/auth"
	"testing"
)

func TestAuthMiddleware_NoToken(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("401 != %d", rr.Code)
	}
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	os.Setenv("JWT_METHOD", "HS256")
	os.Setenv("JWT_SECRET", "test-secret-key")

	token, _ := auth.GenerateToken(6)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	// Проверяем, что вернулся 200
	 if rr.Code != http.StatusOK {
		t.Errorf("200 != %d", rr.Code)
	 }
}
