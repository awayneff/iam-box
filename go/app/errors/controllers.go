// app/errors/controllers.go

package errors

import "errors"

var (
	ErrLimitViolation     = errors.New("the limit value violates the server threshold")
	ErrOffsetViolation    = errors.New("the offset value violates the server threshold")
	ErrPermissionNotFound = errors.New("permission not found")
	ErrUnauthorized       = errors.New("unauthorized")
)
