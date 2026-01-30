package usecase

import (
	"context"
	"time"
)

const DefaultAllowance = 5000.0

type DailyReportRow struct {
	DNI, FirstName, LastName string
	WorkDate                 time.Time

	CheckInAt  *time.Time
	CheckOutAt *time.Time

	HourlyRate   float64
	Allowance    float64
	HasAllowance bool // 👈 viene de employee
}

type ReportsStore interface {
	GetDailyRow(ctx context.Context, dni string, date time.Time) (DailyReportRow, bool, error)
	GetWeeklyRows(ctx context.Context, dni string, from, to time.Time) ([]DailyReportRow, bool, error)
}

type ReportsService struct {
	store ReportsStore
}

func NewReportsService(store ReportsStore) *ReportsService {
	return &ReportsService{store: store}
}

func (s *ReportsService) Daily(ctx context.Context, dni string, date time.Time) (DailyReport, error) {
	row, ok, err := s.store.GetDailyRow(ctx, dni, date)
	if err != nil {
		return DailyReport{}, err
	}
	if !ok {
		return DailyReport{}, ErrEmployeeNotFound
	}
	return buildDailyReport(row), nil
}

func (s *ReportsService) Weekly(ctx context.Context, dni string, from, to time.Time) (WeeklyReport, error) {
	rows, ok, err := s.store.GetWeeklyRows(ctx, dni, from, to)
	if err != nil {
		return WeeklyReport{}, err
	}
	if !ok {
		return WeeklyReport{}, ErrEmployeeNotFound
	}

	days := make([]DailyReport, 0, len(rows))
	totalWeekRaw := 0.0 // ✅ acumulamos en crudo

	for _, r := range rows {
		dr := buildDailyReport(r)
		days = append(days, dr)

		// cálculo semanal crudo (NO usar dr.Total)
		if r.CheckInAt != nil && r.CheckOutAt != nil {
			hoursRaw := round2(r.CheckOutAt.Sub(*r.CheckInAt).Hours())

			allowance := 0.0
			if r.HasAllowance {
				allowance = DefaultAllowance
			}

			totalWeekRaw += (hoursRaw * r.HourlyRate) + allowance
		}
	}

	return WeeklyReport{
		DNI:       dni,
		FromDate:  from,
		ToDate:    to,
		Days:      days,
		TotalWeek: round2(totalWeekRaw),
	}, nil
}

func buildDailyReport(r DailyReportRow) DailyReport {
	rep := DailyReport{
		DNI:       r.DNI,
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Date:      r.WorkDate,

		CheckInAt:  r.CheckInAt,
		CheckOutAt: r.CheckOutAt,

		HourlyRate: r.HourlyRate,
	}

	// NO_SHIFT
	if r.CheckInAt == nil {
		rep.Status = ShiftNoShift
		return rep
	}

	// OPEN
	if r.CheckOutAt == nil {
		rep.Status = ShiftOpen
		return rep
	}

	// CLOSED
	rep.Status = ShiftClosed

	hoursRaw := round2(r.CheckOutAt.Sub(*r.CheckInAt).Hours())

	// 👉 VALIDACIÓN DE VIÁTICO (REGLA DE NEGOCIO)
	allowance := 0.0
	if r.HasAllowance {
		allowance = DefaultAllowance
	}

	totalRaw := (hoursRaw * r.HourlyRate) + allowance

	rep.HoursWorked = &hoursRaw       // horas exactas
	rep.Allowance = allowance         // explícito en el reporte
	rep.Total = ptr(round2(totalRaw)) // plata redondeada

	return rep
}
