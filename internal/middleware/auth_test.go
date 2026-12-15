package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"shortener/contextkeys"
	"shortener/internal/auth"
	"testing"
)

func setupRS256Method(t *testing.T) {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("invalid generate token: %v", err)
	}

	privPem := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA private key",
		Bytes: x509.MarshalPKCS1PrivateKey(privKey),
	})

	pubPem := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA public key",
		Bytes: x509.MarshalPKCS1PublicKey(&privKey.PublicKey),
	})

	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	if err := os.WriteFile("private.pem", privPem, 0600); err != nil {
		t.Fatalf("error write file : %v", err)
	}
	if err := os.WriteFile("public.pem", pubPem, 0644); err != nil {
		t.Fatalf("error write file : %v", err)
	}

	t.Setenv("JWT_METHOD", "RS256")
}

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

func TestAuthMiddleware_HS256_ValidToken(t *testing.T) {
	t.Setenv("JWT_METHOD", "HS256")
	t.Setenv("JWT_SECRET", "test-secret-key")

	token, err := auth.GenerateToken(42)
	if err != nil {
		t.Fatal("invalid generate token")
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
		if !ok || userID != 42 {
			t.Errorf("42 != %d", userID)
		}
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

func TestAuthMiddleware_RS256_ValidToken(t *testing.T) {
	setupRS256Method(t)

	ID := 42

	token, err := auth.GenerateToken(ID)
	if err != nil {
		t.Fatal("invalid generate token")
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
		if !ok || userID != ID {
			t.Errorf("42 != %d", userID)
		}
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

func TestAuthMiddleware_RS256_InvalidToken(t *testing.T) {
	setupRS256Method(t)

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("error: handler should not have been launched")
	})
	handler := AuthMiddleware(nextHandler)

	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer bad-token")

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("401 != %d", rr.Code)
	}
}
