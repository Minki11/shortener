package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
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

func TestGenerateAndParseToken_HS256(t *testing.T) {
	os.Setenv("JWT_METHOD", "HS256")
	os.Setenv("JWT_SECRET", "my-secret-key")
	userID := 42

	token, err := GenerateToken(userID)
	if err != nil {
		t.Fatalf("Error generate token %v", err)
	}

	if token == "" {
		t.Fatalf("Token is empty")
	}

	parseUserID, err := ParseToken(token)
	if err != nil {
		t.Fatalf("error parse token %v", err)
	}

	if parseUserID != userID {
		t.Errorf("id %d != %d", userID, parseUserID)
	}
}

func TestParseToken_HS256_Invalid(t *testing.T) {
	os.Setenv("JWT_METHOD", "HS256")
	os.Setenv("JWT_SECRET", "my-secret-key")

	_, err := ParseToken("Invalid-token")
	if err == nil {
		t.Fatalf("error parse token %v", err)
	}
}

func TestGenerateAndParseToken_RS256(t *testing.T) {
	setupRS256Method(t)
	userID := 42

	token, err := GenerateToken(userID)
	if err != nil {
		t.Fatalf("Error generate token %v", err)
	}

	if token == "" {
		t.Fatalf("Token is empty")
	}

	parseUserID, err := ParseToken(token)
	if err != nil {
		t.Fatalf("error parse token %v", err)
	}

	if parseUserID != userID {
		t.Errorf("id %d != %d", userID, parseUserID)
	}
}

func TestParseToken_RS256_Invalid(t *testing.T) {
	setupRS256Method(t)
	os.Setenv("JWT_METHOD", "HS256")
	os.Setenv("JWT_SECRET", "my-secret-key")

	_, err := ParseToken("Invalid-token")
	if err == nil {
		t.Fatalf("error parse token %v", err)
	}
}
