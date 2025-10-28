package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"privezu-seirvice/internal/usecase/trip"
)

type (
	createUseCase interface {
		Create(dto *trip.CreateDTO) error
	}

	CreateHandler struct {
		useCase createUseCase
	}

	CreateRequest struct {
		ID       uint64  `json:"id"`
		CityID   string  `json:"cityID"`
		UserID   string  `json:"userID"`
		Address  *string `json:"address"`
		From     *string `json:"from"`
		MinPrice *string `json:"minPrice"`
		To       *string `json:"to"`
	}
)

func NewCreateHandler(useCase createUseCase) *CreateHandler {
	return &CreateHandler{useCase: useCase}
}

func (s *CreateRequest) Valid() bool {
	if s.ID == 0 {
		return false
	}

	if s.CityID == "" {
		return false
	}

	if s.UserID == "" {
		return false
	}

	return true
}

func (s *CreateHandler) InitHandleFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		request, err := httRequestToRequest(r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		_ = request

		err = s.useCase.Create(&trip.CreateDTO{})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
}

func httRequestToRequest(r *http.Request) (*CreateRequest, error) {
	requestBody, err := getRequestBody(r)
	if err != nil {
		return nil, err
	}

	request, err := convertRequestToTrip(requestBody)
	if err != nil {
		return nil, err
	}

	log.Println("request", request)

	if !request.Valid() {
		return nil, errors.New("invalid request")
	}

	return request, err
}

func convertRequestToTrip(tripJson []byte) (trip *CreateRequest, err error) {
	trip = new(CreateRequest)
	return trip, json.Unmarshal(tripJson, trip)
}

func getRequestBody(r *http.Request) ([]byte, error) {
	if r == nil {
		return nil, errors.New("Request cannot be nil")
	}
	return io.ReadAll(r.Body)
}
