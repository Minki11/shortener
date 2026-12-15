package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"shortener/internal/auth"
	"shortener/internal/models"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type MockUserRepo struct {
	UserToReturn models.User
	ErrToReturn  error
}

func (m *MockUserRepo) GetUserByEmail(email string) (models.User, error) {
	return m.UserToReturn, m.ErrToReturn
}

func (m *MockUserRepo) Register(email string, password string) (models.User, error) {
	return m.UserToReturn, m.ErrToReturn
}

func (m *MockUserRepo) SaveRefreshToken(userID int, tokenHash string, expiresAt time.Time) error {
	return m.ErrToReturn
}

func (m *MockUserRepo) GetUserIDByRefreshToken(tokenHash string) (int, error) {
	return m.UserToReturn.ID, m.ErrToReturn
}

func (m *MockUserRepo) DeleteRefreshToken(tokenHash string) error {
	return m.ErrToReturn
}

type token struct {
	AccessToken string `json:"access_token"`
	UserId      int    `json:"user_id"`
}

func TestLoginHandler_OK(t *testing.T) {
	PasswordHash, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
	user := models.User{
		ID:           1,
		Email:        "test@mail.ru",
		PasswordHash: string(PasswordHash),
		CreatedAt:    time.Now(),
	}

	mockRepo := &MockUserRepo{
		UserToReturn: user,
		ErrToReturn:  nil,
	}

	handler := NewUserHandler(mockRepo)

	body := strings.NewReader(`{"email": "test@mail.ru", "password": "123"}`)

	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.LoginHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status code != %d", http.StatusOK)
	}

	var token token
	if err := json.NewDecoder(rr.Body).Decode(&token); err != nil {
		t.Fatalf("error take access token %v", err)
	}

	if token.AccessToken == "" {
		t.Fatal("invalid generate access token")
	}

	userID, _:=auth.ParseToken(token.AccessToken)

	if userID!=user.ID{
		t.Errorf("userID != %d", userID)
	}
}
