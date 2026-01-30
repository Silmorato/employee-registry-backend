package dto

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

var ErrInvalidCheckOutRequest = errors.New("invalid check-out request")

type CheckOutRequest struct {
	DNI       string   `json:"dni"`
	Allowance *float64 `json:"allowance,omitempty"`
}

func DecodeCheckOut(r *http.Request) (CheckOutRequest, error) {
	var req CheckOutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return CheckOutRequest{}, ErrInvalidCheckOutRequest
	}

	req.DNI = strings.TrimSpace(req.DNI)
	if req.DNI == "" {
		return CheckOutRequest{}, ErrInvalidCheckOutRequest
	}
	if req.Allowance != nil && *req.Allowance < 0 {
		return CheckOutRequest{}, ErrInvalidCheckOutRequest
	}

	return req, nil
}
