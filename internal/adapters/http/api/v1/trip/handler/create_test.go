package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"privezu-seirvice/internal/infrastructure/db/postgres/fake"
	"privezu-seirvice/internal/usecase/trip"
)

func TestTrip_CreateTripHandler(t *testing.T) {
	// Тоже методология TDD + паттерн AAA

	// Набор тестов или ожидаемого поведения
	req := httptest.NewRequest("POST", "/trip", bytes.NewBuffer([]byte(`{"id": 1}`)))
	badRequest := httptest.NewRequest("POST", "/trip", bytes.NewBuffer([]byte(`{"id": 1`)))
	nilBodyInternalError := httptest.NewRequest("POST", "/trip", bytes.NewBuffer(nil))

	w := httptest.NewRecorder()

	fakeTrip := fake.NewFakeTrip()

	useCase := trip.NewCreateUseCase(fakeTrip)
	// fake use case
	h := NewCreateHandler(useCase).InitHandleFunc()

	h.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	h.ServeHTTP(w, badRequest)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	h.ServeHTTP(w, nilBodyInternalError)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
