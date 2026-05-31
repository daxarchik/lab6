package internal

import (
	"encoding/json"
	"net/http"
)

type StatusResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// StatusHandler повертає JSON-статус нашого процесора
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := StatusResponse{
		Status:  "healthy",
		Version: "v2.0.0",
	}

	json.NewEncoder(w).Encode(response)
}
