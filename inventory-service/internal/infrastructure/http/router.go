package http_adapter

import (
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRoutes(r *mux.Router, handler *Handler) {

	r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}).Methods(http.MethodGet)

}
