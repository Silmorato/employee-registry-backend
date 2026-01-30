package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShiftStore struct {
	db *pgxpool.Pool
}

func NewShiftStore(db *pgxpool.Pool) *ShiftStore {
	return &ShiftStore{
		db: db,
	}
}

// Método de prueba: solo verifica conexión
func (s *ShiftStore) Ping(ctx context.Context) error {
	var one int
	err := s.db.QueryRow(ctx, "SELECT 1").Scan(&one)
	if err != nil {
		return fmt.Errorf("db ping failed: %w", err)
	}
	return nil
}

func (s *ShiftStore) CheckIn(ctx context.Context, employeeID string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO work_shift (employee_id, work_date, check_in_at)
		VALUES ($1, CURRENT_DATE, NOW())
	`, employeeID)
	return err
}

func (s *ShiftStore) FindEmployeeIDByDNI(ctx context.Context, dni string) (string, error) {
	var employeeID string
	err := s.db.QueryRow(ctx, `
		SELECT id FROM employee WHERE dni = $1
	`, dni).Scan(&employeeID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return employeeID, err
}

func (s *ShiftStore) HasOpenShiftToday(ctx context.Context, employeeID string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM work_shift
			WHERE employee_id = $1
			  AND work_date = CURRENT_DATE
			  AND check_out_at IS NULL
		)
	`, employeeID).Scan(&exists)
	return exists, err
}

func (s *ShiftStore) CheckOut(ctx context.Context, employeeID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE work_shift
		SET check_out_at = NOW()
		WHERE employee_id = $1
		  AND work_date = CURRENT_DATE
		  AND check_out_at IS NULL
	`, employeeID)
	return err
}
