package main

import (
	"empleadas-api/internal/dto"
	"empleadas-api/internal/usecase"
	"errors"
	"net/http"
)

type ShiftHandler struct {
	service *usecase.ShiftService
}

func NewShiftHandler(service *usecase.ShiftService) *ShiftHandler {
	return &ShiftHandler{service: service}
}

type checkInRequest struct {
	EmployeeID string `json:"employee_id"`
}

func (h *ShiftHandler) PingDB(w http.ResponseWriter, r *http.Request) {
	if err := h.service.PingDB(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("DB OK"))
}

func (h *ShiftHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req, err := dto.DecodeCheckIn(r)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if err := h.service.CheckInDNI(r.Context(), req.DNI); err != nil {
		if errors.Is(err, usecase.ErrEmployeeNotFound) {
			http.Error(w, "employee not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"checked_in"}`))
}

func (h *ShiftHandler) CheckOut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req, err := dto.DecodeCheckOut(r)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if err := h.service.CheckOutByDNI(r.Context(), req.DNI); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"checked_out"}`))
}
