package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"library-management-api/internal/response"
)

const maxBodySize = 1 << 20

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "id оң бүтін сан болуы керек")
		return 0, false
	}
	return id, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		message := "JSON форматы қате: " + err.Error()
		if errors.Is(err, io.EOF) {
			message = "Сұраныс денесі бос"
		}
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", message)
		return false
	}
	if decoder.More() {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Сұраныс денесінде тек бір JSON объект болуы керек")
		return false
	}
	return true
}

func respond(w http.ResponseWriter, status int, result any, err error) {
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, status, result)
}
