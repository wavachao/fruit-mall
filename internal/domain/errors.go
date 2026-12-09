package domain

import "net/http"

// AppError represents a domain-level error mapped to an HTTP status by the delivery layer.
type AppError struct {
	Status int
	Msg    string
}

func (e AppError) Error() string { return e.Msg }

func ErrInvalid(msg string) error      { return AppError{Status: http.StatusBadRequest, Msg: msg} }
func ErrUnauthorized(msg string) error { return AppError{Status: http.StatusUnauthorized, Msg: msg} }
func ErrForbidden(msg string) error    { return AppError{Status: http.StatusForbidden, Msg: msg} }
func ErrNotFound(msg string) error     { return AppError{Status: http.StatusNotFound, Msg: msg} }
func ErrConflict(msg string) error     { return AppError{Status: http.StatusConflict, Msg: msg} }
func ErrRateLimit(msg string) error    { return AppError{Status: http.StatusTooManyRequests, Msg: msg} }
func ErrUnavailable(msg string) error  { return AppError{Status: http.StatusServiceUnavailable, Msg: msg} }
func ErrBadGateway(msg string) error   { return AppError{Status: http.StatusBadGateway, Msg: msg} }
