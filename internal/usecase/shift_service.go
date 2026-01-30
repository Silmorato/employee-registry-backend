package usecase

import (
	"context"
)

type ShiftStore interface {
	Ping(ctx context.Context) error

	FindEmployeeIDByDNI(ctx context.Context, dni string) (string, error)
	CheckIn(ctx context.Context, DNI string) error
	CheckOut(ctx context.Context, employeeID string) error
	HasOpenShiftToday(ctx context.Context, employeeID string) (bool, error)
}

type ShiftService struct {
	store ShiftStore
}

func NewShiftService(store ShiftStore) *ShiftService {
	return &ShiftService{store: store}
}

func (s *ShiftService) PingDB(ctx context.Context) error {
	return s.store.Ping(ctx)
}

func (s *ShiftService) CheckInDNI(ctx context.Context, DNI string) error {
	employeeID, err := s.store.FindEmployeeIDByDNI(ctx, DNI)
	if err != nil {
		return err
	}
	if employeeID == "" {
		return ErrEmployeeNotFound
	}
	return s.store.CheckIn(ctx, employeeID)
}

func (s *ShiftService) CheckOutByDNI(ctx context.Context, dni string) error {
	employeeID, err := s.store.FindEmployeeIDByDNI(ctx, dni)
	if err != nil {
		return err
	}
	if employeeID == "" {
		return ErrEmployeeNotFound
	}

	open, err := s.store.HasOpenShiftToday(ctx, employeeID)
	if err != nil {
		return err
	}
	if !open {
		return ErrNoOpenShiftToday
	}

	return s.store.CheckOut(ctx, employeeID)
}
