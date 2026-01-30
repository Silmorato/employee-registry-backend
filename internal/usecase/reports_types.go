package usecase

import "time"

type ShiftStatus string

const (
	ShiftNoShift ShiftStatus = "NO_SHIFT"
	ShiftOpen    ShiftStatus = "OPEN"
	ShiftClosed  ShiftStatus = "CLOSED"
)

type DailyReport struct {
	DNI       string `json:"dni"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`

	Date       time.Time  `json:"date"`
	CheckInAt  *time.Time `json:"check_in_at,omitempty"`
	CheckOutAt *time.Time `json:"check_out_at,omitempty"`

	HourlyRate float64 `json:"hourly_rate"`
	Allowance  float64 `json:"allowance"`

	HoursWorked *float64    `json:"hours_worked,omitempty"`
	Total       *float64    `json:"total,omitempty"`
	Status      ShiftStatus `json:"status"`
}

type WeeklyReport struct {
	DNI      string    `json:"dni"`
	FromDate time.Time `json:"from_date"`
	ToDate   time.Time `json:"to_date"`

	Days      []DailyReport `json:"days"`
	TotalWeek float64       `json:"total_week"`
}
