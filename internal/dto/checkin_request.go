package dto

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

var ErrInvalidCheckInRequest = errors.New("invalid check-in request")

type CheckInRequest struct {
	DNI string `json:"dni"`
}

func DecodeCheckIn(r *http.Request) (CheckInRequest, error) {
	var req CheckInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return CheckInRequest{}, ErrInvalidCheckInRequest
	}

	req.DNI = strings.TrimSpace(req.DNI)
	if req.DNI == "" {
		return CheckInRequest{}, ErrInvalidCheckInRequest
	}

	return req, nil
}
