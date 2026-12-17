package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"shortener/internal/contextkeys"
	"shortener/internal/auth"
	"shortener/internal/models"
	"shortener/internal/utils"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[A-Za-z0-9._%\+-]+@[a-z0-9]+\.[a-z]{2,4}$`)

type UserStore interface {
	Register(email, password string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
	SaveRefreshToken(userID int, tokenHash string, expiresAt time.Time) error
	GetUserIDByRefreshToken(tokenHash string) (int, error)
	DeleteRefreshToken(tokenHash string) error
}

type UserHandler struct {
	repo UserStore
}

func NewUserHandler(repo UserStore) *UserHandler {
	return &UserHandler{repo: repo}
}

// RegisterHandler регистрирует пользователя
// @Summary Зарегистрирывать пользователя
// @Description Создает пользователя в бд
// @Tags user
// @Accept json
// @Produce json
// @Param input body models.RegisterRequest true "Данные для регистрации пользователя"
// @Success 201 {object} models.User
// @Failure 400 {string} string "Invalid JSON"
// @Failure 500 {string} string "Internal Server Error"
// @Router /register [post]
func (u *UserHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "Error decode user", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		WriteError(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	if !emailRegex.MatchString(req.Email) {
		WriteError(w, "Error: email is bad", http.StatusBadRequest)
		return
	}

	//bcrypt обрезает пароли длиннее 72 байт и выдает ошибку в новых версиях
	if len(req.Password) > 72 {
		WriteError(w, "Error len password <= 72", http.StatusBadRequest)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		WriteError(w, "Error hash password", http.StatusInternalServerError)
		return
	}

	userResult := models.User{
		Email:        req.Email,
		PasswordHash: string(passwordHash),
	}

	user, err := u.repo.Register(userResult.Email, userResult.PasswordHash)
	if err != nil {
		WriteError(w, "Error creat user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(user); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// LoginHandler логин пользователя
// @Summary Залогиниться пользователю
// @Description Вход пользователя и получение токена
// @Tags user
// @Accept json
// @Produce json
// @Param input body models.RegisterRequest true "Данные для входа пользователя"
// @Success 200 {object} map[string]interface{} "access_token: string, user_id: int"
// @Failure 400 {string} string "Invalid JSON"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /login [post]
func (u *UserHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "Error decode user", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		WriteError(w, "Error email or password", http.StatusBadRequest)
		return
	}

	if !emailRegex.MatchString(req.Email) {
		WriteError(w, "Error: email is bad", http.StatusBadRequest)
		return
	}

	user, err := u.repo.GetUserByEmail(req.Email)
	if err != nil {
		WriteError(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	err1 := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err1 != nil {
		WriteError(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := auth.GenerateToken(user.ID)
	if err != nil {
		WriteError(w, "Error generate access token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := utils.GenerateCode(64)
	if err != nil {
		WriteError(w, "Error generate refresh token", http.StatusInternalServerError)
		return
	}

	saveErr := u.repo.SaveRefreshToken(user.ID, auth.HashToken(refreshToken), time.Now().Add(30*24*time.Hour))
	if saveErr != nil {
		WriteError(w, "Error save refresh token", http.StatusInternalServerError)
		return
	}

	secureStr := os.Getenv("COOKIE_SECURE")
	secureBool := secureStr == "true"

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   secureBool, //true только в прод
		SameSite: http.SameSiteStrictMode,
		MaxAge:   60 * 60 * 24 * 30,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"access_token": accessToken,
		"user_id":      user.ID,
	}); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// RefreshHandler обновление токенов
// @Summary Обновляет Access токен, используя Refresh токен из HttpOnly cookie
// @Description Обновление токенов через frontend
// @Tags user
// @Produce json
// @Success 200 {object} map[string]interface{} "access_token: string, user_id: int"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /refresh [post]
func (u *UserHandler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		WriteError(w, "missing or invalid session cookie", http.StatusUnauthorized)
		return
	}

	userID, err := u.repo.GetUserIDByRefreshToken(auth.HashToken(cookie.Value))
	if err != nil {
		WriteError(w, "refresh token is bad", http.StatusUnauthorized)
		return
	}

	deleteErr := u.repo.DeleteRefreshToken(auth.HashToken(cookie.Value))
	if deleteErr != nil {
		WriteError(w, "Error delete refresh token", http.StatusInternalServerError)
		return
	}

	accessToken, err := auth.GenerateToken(userID)
	if err != nil {
		WriteError(w, "Error generate access token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := utils.GenerateCode(64)
	if err != nil {
		WriteError(w, "Error generate refresh token", http.StatusInternalServerError)
		return
	}

	saveErr := u.repo.SaveRefreshToken(userID, auth.HashToken(refreshToken), time.Now().Add(time.Hour*24*30))
	if saveErr != nil {
		WriteError(w, "Error save refresh token", http.StatusInternalServerError)
		return
	}

	secureStr := os.Getenv("COOKIE_SECURE")
	secureBool := secureStr == "true"

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   secureBool, //true только в прод
		SameSite: http.SameSiteStrictMode,
		MaxAge:   60 * 60 * 24 * 30,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"access_token": accessToken,
		"user_id":      userID,
	}); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// LogOutHandler выход пользователя
// @Summary Выход пользователя
// @Description Выход пользователя из системы
// @Tags user
// @Produce json
// @Success 204 {object} string "No Content"
// @Failure 500 {string} string "Internal Server Error"
// @Router /logout [post]
func (u *UserHandler) LogOutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err == nil {
		errDel := u.repo.DeleteRefreshToken(auth.HashToken(cookie.Value))
		if errDel != nil {
			WriteError(w, "Error logout", http.StatusInternalServerError)
			return
		}
	}

	secureStr := os.Getenv("COOKIE_SECURE")
	secureBool := secureStr == "true"

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secureBool,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusNoContent)
}

// ProfileHandler профиль
// @Summary Профиль пользователя
// @Description Заход в профиль (простая проверка для токенов)
// @Tags user
// @Produce json
// @Success 200 {object} map[string]interface{} "message: string, user_id: int"
// @Failure 401 {string} string "Unauthorized"
// @Security BearerAuth
// @Router /api/profile [get]
func (u *UserHandler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
	if !ok {
		WriteError(w, "Unauthorized: userID not found in context", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"message": "good login",
		"userID":  userID,
	}); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}
