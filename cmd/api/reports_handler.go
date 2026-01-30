package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"empleadas-api/internal/usecase"
)

type ReportsHandler struct {
	service *usecase.ReportsService
}

func NewReportsHandler(service *usecase.ReportsService) *ReportsHandler {
	return &ReportsHandler{service: service}
}

func (h *ReportsHandler) Daily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	dni := r.URL.Query().Get("dni")
	dateStr := r.URL.Query().Get("date")
	if dni == "" || dateStr == "" {
		http.Error(w, "missing dni or date", http.StatusBadRequest)
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date format (expected YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	rep, err := h.service.Daily(r.Context(), dni, date)
	if err != nil {
		if errors.Is(err, usecase.ErrEmployeeNotFound) {
			http.Error(w, "employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, rep)
}

func (h *ReportsHandler) Weekly(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	dni := r.URL.Query().Get("dni")
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if dni == "" || fromStr == "" || toStr == "" {
		http.Error(w, "missing dni, from or to", http.StatusBadRequest)
		return
	}

	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		http.Error(w, "invalid from format (expected YYYY-MM-DD)", http.StatusBadRequest)
		return
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		http.Error(w, "invalid to format (expected YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	if to.Before(from) {
		http.Error(w, "`to` must be >= `from`", http.StatusBadRequest)
		return
	}

	rep, err := h.service.Weekly(r.Context(), dni, from, to)
	if err != nil {
		if errors.Is(err, usecase.ErrEmployeeNotFound) {
			http.Error(w, "employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, rep)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
