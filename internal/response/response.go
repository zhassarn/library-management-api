package response

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type APIResponse struct {
	StatusCode   int     `json:"statusCode"`
	IsSuccess    bool    `json:"isSuccess"`
	Result       any     `json:"result"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
}

type CodedError interface {
	error
	StatusCode() int
	ErrorCode() string
}

func JSON(w http.ResponseWriter, status int, result any) {
	write(w, APIResponse{StatusCode: status, IsSuccess: true, Result: result})
}

func Error(w http.ResponseWriter, status int, code, message string) {
	write(w, APIResponse{StatusCode: status, IsSuccess: false, ErrorCode: &code, ErrorMessage: &message})
}

func FromError(w http.ResponseWriter, err error) {
	var coded CodedError
	if errors.As(err, &coded) {
		Error(w, coded.StatusCode(), coded.ErrorCode(), coded.Error())
		return
	}
	log.Printf("unexpected error: %v", err)
	Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Сервердің ішкі қатесі")
}

func write(w http.ResponseWriter, body APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(body.StatusCode)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("response encode error: %v", err)
	}
}
