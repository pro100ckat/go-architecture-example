package handler

import (
	"net/http"

	"privezu-seirvice/internal/usecase/trip"
)

type ListResponse struct{}

type listUseCase interface {
	List() (trip.ListDTO, error)
}

type ListHandler struct {
	useCase listUseCase
}

func NewListHandler(useCase listUseCase) *ListHandler {
	return &ListHandler{useCase: useCase}
}

func (s *ListHandler) InitHandleFunc() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, err := s.useCase.List()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
