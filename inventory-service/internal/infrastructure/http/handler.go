package http_adapter

import (
	"encoding/json"
	application "inventory-service/internal/application/ports"
	"inventory-service/internal/domain"
	"net/http"
)

type Handler struct {
	Service application.ItemServicePort
}

func NewHandler(service application.ItemServicePort) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) AddNewItem(w http.ResponseWriter, r *http.Request) {
	var item domain.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	id, err := h.Service.AddItem(item)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(id))

}
