package internal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusHandler(t *testing.T) {
	// Створюємо фейковий HTTP-запит
	req, err := http.NewRequest("GET", "/status", nil)
	if err != nil {
		t.Fatal(err)
	}

	// NewRecorder виступає в ролі "віртуального" клієнта-записувача відповіді
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(StatusHandler)

	// Викликаємо обробник напряму
	handler.ServeHTTP(rr, req)

	// 1. Перевіряємо HTTP-статус
	assert.Equal(t, http.StatusOK, rr.Code)

	// 2. Перевіряємо валідність JSON-тіла відповіді
	var response StatusResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)

	assert.NoError(t, err)
	assert.Equal(t, "healthy", response.Status)
	assert.Equal(t, "v2.0.0", response.Version)
}
