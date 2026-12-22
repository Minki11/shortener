package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Error struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, comment string, status int) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	res := &Error{Error: comment}
	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, "error WriteError", http.StatusInternalServerError)
		return
	}
}

// NotFoundHandler Своя 404 
// @Summary Своя 404 
// @Description Выводит ошибку 404
// @Tags response
// @Produce json
// @Router / [get]
func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"Error": "page not fount",
		"path":  r.URL.Path,
	}); err != nil {
		slog.Error("Error encoding response", "error", err)
	}
}
