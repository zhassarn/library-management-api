package services

import "net/http"

type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) StatusCode() int {
	return e.Status
}

func (e *AppError) ErrorCode() string {
	return e.Code
}

func newError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func badRequest(code, message string) *AppError {
	return newError(http.StatusBadRequest, code, message)
}

func notFound(code, message string) *AppError {
	return newError(http.StatusNotFound, code, message)
}

func conflict(code, message string) *AppError {
	return newError(http.StatusConflict, code, message)
}
