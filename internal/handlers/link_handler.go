package handlers

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"shortener/internal/cache"
	"shortener/internal/contextkeys"
	"shortener/internal/models"
	"shortener/internal/repository"
	"shortener/internal/utils"
	"time"

	"github.com/redis/go-redis/v9"
)

type LinkHandler struct {
	repo        *repository.LinkRepo
	cache       *cache.LinkCache
	clicksQuery chan models.ClickEvent
}

func NewLinkHandler(repo *repository.LinkRepo, clicksQuery chan models.ClickEvent, cache *cache.LinkCache) *LinkHandler {
	return &LinkHandler{repo: repo, clicksQuery: clicksQuery, cache: cache}
}

// CreateShortLinkHandler создает короткую ссылку
// @Summary Создать короткую ссылку
// @Description Создает короткую ссылку для авторизованного пользователя
// @Tags links
// @Accept json
// @Produce json
// @Param input body models.CreateLinkRequest true "Данные для ссылки"
// @Success 201 {object} models.LinkResponse
// @Failure 400 {string} string "Invalid JSON"
// @Failure 401 {string} string "Unauthorized"
// @Security BearerAuth
// @Router /api/shorten [post]
func (u *LinkHandler) CreateShortLinkHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
	if !ok {
		WriteError(w, "Unauthorized: userID not found in context", http.StatusUnauthorized)
		return
	}

	var req models.CreateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, "error decode request", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		WriteError(w, "url is null", http.StatusBadRequest)
		return
	}

	shortCode, err := utils.GenerateCode(6)
	if err != nil {
		WriteError(w, "error generate short code", http.StatusInternalServerError)
		return
	}

	_, err = u.repo.CreateLink(userID, req.URL, shortCode)
	if err != nil {
		WriteError(w, "error safe link", http.StatusInternalServerError)
		return
	}

	res := models.LinkResponse{
		OriginalURL: req.URL,
		ShortCode:   shortCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// RedirectHandler перенаправляет по короткой ссылке
// @Summary Редирект
// @Description Перенаправляет пользователя на оригинальный URL
// @Tags links
// @Param code path string true "Короткий код"
// @Failure 404 {string} string "Not Found"
// @Router /redirect/{code} [get]
func (u *LinkHandler) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		http.NotFound(w, r)
		return
	}

	var link models.Link
	var err error

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	link, err = u.cache.Get(ctx, code)
	if err != nil {
		if err != redis.Nil {
			log.Printf("Redis error: %v", err)
		}

		link, err = u.repo.GetByCode(code)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		if err := u.cache.Set(ctx, link); err != nil {
			log.Printf("Cache set error: %v", err)
		}
	}

	queryChan := models.ClickEvent{
		LinkID: link.ID,
		Code:   link.ShortCode,
		Source: utils.NormalizeSource(r.Header.Get("Referer")),
		Date:   time.Now().UTC(),
	}

	select {
	case u.clicksQuery <- queryChan:
	default:
		log.Println("Очередь кликов переполнена, клик потерян")
	}

	// Для правильной аналитики надо статус 302 http.StatusFound
	// Для скорости, чтобы брайзер кешировал страницу и не переходил к серверу 301 http.StatusMovedPermanently
	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

// GetStatsHandler показывает статистику
// @Summary Статистика
// @Description Показывает статистику по короткой ссылке
// @Tags links
// @Produce json
// @Param code path string true "Короткий код"
// @Success 200 {object} models.Link
// @Failure 400 {string} string "Bad Request"
// @Failure 404 {string} string "Not Found"
// @Router /stats/{code} [get]
func (u *LinkHandler) GetStatsHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		WriteError(w, "code not null", http.StatusBadRequest)
		return
	}

	link, err := u.repo.GetByCode(code)
	if err != nil {
		WriteError(w, "error get url", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"id":           link.ID,
		"user_id":      link.UserID,
		"original_url": link.OriginalURL,
		"short_code":   link.ShortCode,
		"clicks":       link.Clicks,
		"created_at":   link.Created_at,
	}); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// LinksUserHandler показывает все ссылки пользователя
// @Summary Ссылки пользователя
// @Description Показывает ссылки авторизованного пользователя
// @Tags links
// @Produce json
// @Success 200 {array} models.Link
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Security BearerAuth
// @Router /api/links [get]
func (u *LinkHandler) LinksUserHandler(w http.ResponseWriter, r *http.Request) {
	userIDVal := r.Context().Value(contextkeys.UserIDKey)
	userID, ok := userIDVal.(int)
	if !ok {
		WriteError(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	links, err := u.repo.LinksGetByIDUser(userID)
	if err != nil {
		WriteError(w, "error get links", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(links); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}
