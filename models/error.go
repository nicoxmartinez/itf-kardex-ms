package models

import (
	"encoding/json"
	"net/http"
	"time"
)

type APIError struct {
	Status    int       `json:"status"`
	Message   string    `json:"error"`
	Detail    string    `json:"detail,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func NewAPIError(status int, message string, detail ...string) APIError {
	var errDetail string
	if len(detail) > 0 {
		errDetail = detail[0]
	}

	return APIError{
		Status:    status,
		Message:   message,
		Detail:    errDetail,
		Timestamp: time.Now().UTC(),
	}
}

func (e APIError) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// Escribe el código HTTP y el cuerpo JSON
func (e APIError) WriteResponse(w http.ResponseWriter) {
	status := e.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(e)
}
