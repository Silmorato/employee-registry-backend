package usecase

import "errors"

var (
	ErrEmployeeNotFound  = errors.New("employee not found")
	ErrNoOpenShiftToday  = errors.New("no open shift today")
	ErrAlreadyCheckedOut = errors.New("already checked out")
)
