package services

import (
	"errors"
	"log"
	"net/http"

	"library-management-api/internal/repository"
)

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

func unauthorized(code, message string) *AppError {
	return newError(http.StatusUnauthorized, code, message)
}

func notFound(code, message string) *AppError {
	return newError(http.StatusNotFound, code, message)
}

func conflict(code, message string) *AppError {
	return newError(http.StatusConflict, code, message)
}

var ErrDatabaseUnavailable = newError(http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Дерекқор уақытша қолжетімсіз")

func dbError(err error) error {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	if _, ok := repository.CheckViolation(err); ok {
		return conflict("CONSTRAINT_VIOLATION", "Дерекқор шектеуі бұзылды")
	}
	if repository.IsQueryError(err) {
		log.Printf("SQL қатесі: %v", err)
		return newError(http.StatusInternalServerError, "DB_QUERY_ERROR", "Дерекқор сұранысын орындау қатесі")
	}
	log.Printf("дерекқорға қосылу қатесі: %v", err)
	return ErrDatabaseUnavailable
}

func notFoundOr(err error, nf *AppError) error {
	if errors.Is(err, repository.ErrNotFound) {
		return nf
	}
	return dbError(err)
}
