package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"shortener/internal/contextkeys"
	"shortener/internal/helpers"
	"shortener/internal/models"

	"time"
)

type AnalyticsStore interface {
	GetDailyStats(linkID int, from, to time.Time) ([]models.DailyStat, error)
	GetSources(linkID, limit int) ([]models.SourceStat, error)
	GetTopLinks(userID, limit int) ([]models.TopLink, error)
	GetByCode(code string) (models.Link, error)
}

type AnalyticsHandler struct {
	repo AnalyticsStore
}

func NewAnalyticsHandler(repo AnalyticsStore) *AnalyticsHandler {
	return &AnalyticsHandler{repo: repo}
}

// DailyStatsHandler Показывает статистику ссылки в конкретные дни
// @Summary Статистика по дням
// @Description Показывает статистику ссылки в конкретные дни
// @Tags analytics
// @Produce json
// @Param code path string true "Короткий код ссылки"
// @Param from query string false "Начальная дата (формат YYYY-MM-DD)"
// @Param to query string false "Конечная дата (формат YYYY-MM-DD)"
// @Success 200 {array} models.DailyStat
// @Failure 400 {string} string "Error format date, or code, or from/to"
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal Server Error"
// @Security BearerAuth
// @Router /api/links/{code}/stats/daily [get]
func (u *AnalyticsHandler) DailyStatsHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		WriteError(w, "code is required", http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
	if !ok {
		WriteError(w, "error unauthorized", http.StatusUnauthorized)
		return
	}

	link, err := u.repo.GetByCode(code)
	if err != nil {
		WriteError(w, "error get link", http.StatusNotFound)
		return
	}

	// 404, чтобы не раскрывать существование ссылки
	if link.UserID != userID {
		WriteError(w, "error link not found", http.StatusNotFound)
		return
	}

	query := r.URL.Query()
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	if query.Get("from") != "" {
		from, err = time.Parse("2006-01-02", query.Get("from"))
		if err != nil {
			WriteError(w, "invalid 'from' date format, expected YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	if query.Get("to") != "" {
		to, err = time.Parse("2006-01-02", query.Get("to"))
		if err != nil {
			WriteError(w, "invalid 'to' date format, expected YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	if from.After(to) {
		WriteError(w, "'from' date cannot be after 'to' date", http.StatusBadRequest)
		return
	}

	stats, err := u.repo.GetDailyStats(link.ID, from, to)
	if err != nil {
		WriteError(w, "error get daily stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// SourcesHandler Показывает статистику доменов
// @Summary Статистика по источникам переходов
// @Description Возвращает топ доменов (Referer), с которых переходили по короткой ссылке
// @Tags analytics
// @Produce json
// @Param code path string true "Короткий код ссылки"
// @Param limit query int false "Количество записей (по умолчанию 20, максимум 100)"
// @Success 200 {array} models.SourceStat
// @Failure 400 {string} string "Error format code, or limit"
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal Server Error"
// @Security BearerAuth
// @Router /api/links/{code}/stats/sources [get]
func (u *AnalyticsHandler) SourcesHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		WriteError(w, "code is required", http.StatusBadRequest)
		return
	}

	userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
	if !ok {
		WriteError(w, "error unauthorized", http.StatusUnauthorized)
		return
	}

	link, err := u.repo.GetByCode(code)
	if err != nil {
		WriteError(w, "error get link", http.StatusNotFound)
		return
	}

	// 404, чтобы не раскрывать существование ссылки
	if link.UserID != userID {
		WriteError(w, "error link not found", http.StatusNotFound)
		return
	}

	limit, err := helpers.ParseLimit(r, 20, 100)
	if err != nil {
		WriteError(w, "invalid 'limit', expected int", http.StatusBadRequest)
		return
	}

	stats, err := u.repo.GetSources(link.ID, limit)
	if err != nil {
		WriteError(w, "error get stat sources", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}

// TopLinksHandler Показывает топ ссылок
// @Summary Топ популярных ссылок пользователя
// @Description Возвращает рейтинг самых кликабельных ссылок текущего пользователя
// @Tags analytics
// @Produce json
// @Param limit query int false "Количество ссылок в топе (по умолчанию 20, максимум 100)"
// @Success 200 {array} models.TopLink
// @Failure 400 {string} string "Error format limit"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Security BearerAuth
// @Router /api/links/top [get]
func (u *AnalyticsHandler) TopLinksHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(contextkeys.UserIDKey).(int)
	if !ok {
		WriteError(w, "error unauthorized", http.StatusUnauthorized)
		return
	}

	limit, err := helpers.ParseLimit(r, 20, 100)
	if err != nil {
		WriteError(w, "invalid 'limit', expected int", http.StatusBadRequest)
		return
	}

	stats, err := u.repo.GetTopLinks(userID, limit)
	if err != nil {
		WriteError(w, "error get top links", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}
