package storage

import (
	"context"
	"errors"
	"time"

	"empleadas-api/internal/usecase"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportsStore struct {
	db *pgxpool.Pool
}

func NewReportsStore(db *pgxpool.Pool) *ReportsStore {
	return &ReportsStore{db: db}
}

func (s *ReportsStore) GetDailyRow(ctx context.Context, dni string, date time.Time) (usecase.DailyReportRow, bool, error) {
	var (
		row usecase.DailyReportRow
	)

	// OJO: usamos LEFT JOIN para que si no hay shift ese día igual devuelva employee.
	// Si no existe employee activo, la query devuelve 0 filas -> ok=false.
	err := s.db.QueryRow(ctx, `
SELECT
  e.dni,
  e.first_name,
  e.last_name,
  $2::date as work_date,
  ws.check_in_at,
  ws.check_out_at,
  COALESCE(ws.allowance, 0) AS allowance,
  COALESCE(hr.amount_per_hour, 0) AS amount_per_hour
FROM employee e
LEFT JOIN work_shift ws
  ON ws.employee_id = e.id AND ws.work_date = $2
LEFT JOIN hourly_rate hr
  ON hr.employee_id = e.id
WHERE e.dni = $1 AND e.active = true;
`, dni, date).Scan(
		&row.DNI,
		&row.FirstName,
		&row.LastName,
		&row.WorkDate,
		&row.CheckInAt,
		&row.CheckOutAt,
		&row.Allowance,
		&row.HourlyRate,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return usecase.DailyReportRow{}, false, nil
	}
	if err != nil {
		return usecase.DailyReportRow{}, false, err
	}

	return row, true, nil
}

func (s *ReportsStore) GetWeeklyRows(ctx context.Context, dni string, from, to time.Time) ([]usecase.DailyReportRow, bool, error) {
	// confirmamos existencia employee activo
	var exists bool
	if err := s.db.QueryRow(ctx, `
SELECT EXISTS(SELECT 1 FROM employee WHERE dni=$1 AND active=true);
`, dni).Scan(&exists); err != nil {
		return nil, false, err
	}
	if !exists {
		return nil, false, nil
	}

	rows, err := s.db.Query(ctx, `
SELECT
  e.dni,
  e.first_name,
  e.last_name,
  ws.work_date,
  ws.check_in_at,
  ws.check_out_at,
  COALESCE(e.has_allowance, false) AS has_allowance,
  COALESCE(hr.amount_per_hour, 0) AS amount_per_hour
FROM employee e
JOIN work_shift ws
  ON ws.employee_id = e.id
LEFT JOIN hourly_rate hr
  ON hr.employee_id = e.id
WHERE e.dni = $1
  AND e.active = true
  AND ws.work_date BETWEEN $2 AND $3
ORDER BY ws.work_date ASC;
`, dni, from, to)
	if err != nil {
		return nil, true, err
	}
	defer rows.Close()

	out := make([]usecase.DailyReportRow, 0)
	for rows.Next() {
		var r usecase.DailyReportRow
		if err := rows.Scan(
			&r.DNI,
			&r.FirstName,
			&r.LastName,
			&r.WorkDate,
			&r.CheckInAt,
			&r.CheckOutAt,
			&r.HasAllowance,
			&r.HourlyRate,
		); err != nil {
			return nil, true, err
		}
		out = append(out, r)
	}

	if err := rows.Err(); err != nil {
		return nil, true, err
	}
	return out, true, nil
}
