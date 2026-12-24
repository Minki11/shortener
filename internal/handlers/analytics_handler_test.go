package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"shortener/internal/contextkeys"
	"shortener/internal/models"
	"testing"
	"time"
)

type Stats struct {
	Daily  []models.DailyStat
	Source []models.SourceStat
	Top    []models.TopLink
}

type MockAnalyticsRepo struct {
	LinkToReturn  models.Link
	statsToReturn Stats
	ErrToReturn   error
}

func (u *MockAnalyticsRepo) GetDailyStats(linkID int, from, to time.Time) ([]models.DailyStat, error) {
	return u.statsToReturn.Daily, u.ErrToReturn
}
func (u *MockAnalyticsRepo) GetSources(linkID, limit int) ([]models.SourceStat, error) {
	return u.statsToReturn.Source, u.ErrToReturn
}
func (u *MockAnalyticsRepo) GetTopLinks(userID, limit int) ([]models.TopLink, error) {
	return u.statsToReturn.Top, u.ErrToReturn
}
func (u *MockAnalyticsRepo) GetByCode(code string) (models.Link, error) {
	return u.LinkToReturn, u.ErrToReturn
}

func TestDailyStatsHandler(t *testing.T) {
	stat := Stats{
		Daily: []models.DailyStat{
			{
				Date:   "2026-12-20",
				Clicks: 10,
			},
		},
	}

	mock := &MockAnalyticsRepo{
		LinkToReturn: models.Link{
			ID:        1,
			UserID:    42,
			ShortCode: "abc123",
		},
		statsToReturn: stat,
		ErrToReturn:   nil,
	}

	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/links/hv4ZNI/stats/daily", nil)
	req.SetPathValue("code", "hv4ZNI")
	ctx := context.WithValue(req.Context(), contextkeys.UserIDKey, 42)
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()
	handler.DailyStatsHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("invalid code 200 != %d", rr.Code)
	}

	var g []models.DailyStat
	if err := json.NewDecoder(rr.Body).Decode(&g); err != nil {
		t.Fatalf("error parse json: %v", err)
	}

	if len(g) != 1 || g[0].Clicks != 10 || g[0].Date != "2026-12-20" {
		t.Error("invalid answer")
	}
}

func TestSourcesHandler(t *testing.T) {
	stat := Stats{
		Source: []models.SourceStat{
			{
				Source: "google.com",
				Clicks: 10,
			},
		},
	}

	mock := &MockAnalyticsRepo{
		LinkToReturn: models.Link{
			ID:        1,
			UserID:    42,
			ShortCode: "abc123",
		},
		statsToReturn: stat,
		ErrToReturn:   nil,
	}

	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/links/hv4ZNI/stats/sources", nil)
	req.SetPathValue("code", "hv4ZNI")
	ctx := context.WithValue(req.Context(), contextkeys.UserIDKey, 42)
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()
	handler.SourcesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("invalid code 200 != %d", rr.Code)
	}

	var g []models.SourceStat
	if err := json.NewDecoder(rr.Body).Decode(&g); err != nil {
		t.Fatalf("error parse json: %v", err)
	}

	if len(g) != 1 || g[0].Clicks != 10 || g[0].Source != "google.com" {
		t.Error("invalid answer")
	}
}

func TestTopLinksHandler(t *testing.T) {
	stat := Stats{
		Top: []models.TopLink{
			{
				Place:       1,
				ShortCode:   "123456",
				OriginalURL: "google.com",
				TotalClicks: 12,
			},
			{
				Place:       2,
				ShortCode:   "654321",
				OriginalURL: "t.me",
				TotalClicks: 6,
			},
		},
	}

	mock := &MockAnalyticsRepo{
		LinkToReturn: models.Link{
			ID:        1,
			UserID:    42,
			ShortCode: "abc123",
		},
		statsToReturn: stat,
		ErrToReturn:   nil,
	}

	handler := NewAnalyticsHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/api/links/top?limit=20", nil)
	ctx := context.WithValue(req.Context(), contextkeys.UserIDKey, 42)
	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()
	handler.TopLinksHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("invalid code 200 != %d", rr.Code)
	}

	var g []models.TopLink
	if err := json.NewDecoder(rr.Body).Decode(&g); err != nil {
		t.Fatalf("error parse json: %v", err)
	}

	if len(g) != 2 || g[0].ShortCode != "123456" || g[0].TotalClicks != 12 {
		t.Error("invalid answer")
	}
}
