package models

import (
	"encoding/json"
	"net/http"
	"time"
)

// HealthResponse representa el payload estándar de estado del servicio.
type HealthResponse struct {
	Service   string `json:"service"`
	Status    string `json:"status"`
	Version   string `json:"version,omitempty"`
	Timestamp string `json:"timestamp"`
}

// Health maneja la consulta de salud del microservicio.
func Health(w http.ResponseWriter, r *http.Request) {
	resp := HealthResponse{
		Service:   "itf-kardex-ms",
		Status:    "ok",
		Version:   "0.1.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	WriteJSON(w, http.StatusOK, resp)
}

// WriteJSON serializa cualquier estructura en JSON y envía el código HTTP correspondiente.
func WriteJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, `{"status":"error","message":"failed to encode response"}`, http.StatusInternalServerError)
	}
}
