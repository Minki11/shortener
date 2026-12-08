package auth

import (
	"os"
	"testing"
)

func TestGenerateAndParseToken(t *testing.T) {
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

func TestParseToken_Invalid(t *testing.T) {
	os.Setenv("JWT_METHOD", "HS256")
	os.Setenv("JWT_SECRET", "my-secret-key")

	_, err := ParseToken("Invalid-token")
	if err == nil {
		t.Fatalf("error parse token %v", err)
	}
}
