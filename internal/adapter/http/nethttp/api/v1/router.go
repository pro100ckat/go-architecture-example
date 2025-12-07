package v1

import (
	"net/http"

	"privezu-seirvice/internal/adapter/http/nethttp/api/v1/health"
	"privezu-seirvice/internal/adapter/http/nethttp/api/v1/trip/handler"
)

func NewRouter(
	tripCreateHandler *handler.CreateHandler,
	tripListHandler *handler.ListHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/trip", tripCreateHandler.InitHandleFunc())
	mux.HandleFunc("/trips", tripListHandler.InitHandleFunc())

	mux.HandleFunc("/health", health.InitHandleFunc())

	mux.HandleFunc("/liveness", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/readiness", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	return mux
}
