package handler

import (
	"OOP/itemStorage/internal/model"
	"OOP/itemStorage/internal/service"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type ItemHandler struct {
	service *service.ItemService
}

func NewItemHandler(svc *service.ItemService) *ItemHandler  {
	return &ItemHandler{
		service: svc,
	}
}

func (h *ItemHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /items", h.List)
	mux.HandleFunc("POST /items", h.Create)
	mux.HandleFunc("GET /items/{id}", h.Get)
	mux.HandleFunc("PUT /items/{id}", h.Update)
	mux.HandleFunc("DELETE /items/{id}", h.Delete)
}

func (r *ItemHandler) List(w http.ResponseWriter, h *http.Request) {
	items, err := r.service.GetAll()
	if err != nil {
		slog.Error("list item", "error", err)
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, items)
}

func (r *ItemHandler) Create(w http.ResponseWriter, h *http.Request) {
	var res model.Item
	if err := json.NewDecoder(h.Body).Decode(&res); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "невалиднвый JSON"})
		return
	}

	item, err := r.service.Create(res)
	if err != nil {
		slog.Error("create item", "error", err)
		handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, item)
}

func (r *ItemHandler) Get(w http.ResponseWriter, h *http.Request) {
	id := h.PathValue("id")

	item, err := r.service.GetByID(id)
	if err != nil {
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, item)
}

func (r *ItemHandler) Update(w http.ResponseWriter, h *http.Request) {
	id := h.PathValue("id")
	
	var item model.Item
	if err := json.NewDecoder(h.Body).Decode(&item); err != nil {
		respondJSON(w, http.StatusBadRequest, 
			map[string]string{"error": "невалидный JSON"})
		return
	}

	updated, err := r.service.Update(id, item)
	if err != nil {
		slog.Error("update item", "id", id, "error", err)
		handleError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, updated)
}

func (r *ItemHandler) Delete(w http.ResponseWriter, h *http.Request) {
	id := h.PathValue("id")

	if err := r.service.Delete(id); err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleError(w http.ResponseWriter, err error) {
	var ve *model.ValidationError
	switch {
		case errors.As(err, &ve):
			respondJSON(w, http.StatusBadRequest, 
				map[string]string{"error": ve.Error()})
		case errors.Is(err, model.ErrNotFound):
			respondJSON(w, http.StatusNotFound, 
				map[string]string{"error": "не найдено"})
		case errors.Is(err, model.ErrAlreadyExists):
			respondJSON(w, http.StatusConflict, 
				map[string]string{"error": "уже существует"})
		default:
			respondJSON(w, http.StatusInternalServerError, 
				map[string]string{"error": "internal error"})
	}
}

func respondJSON(w http.ResponseWriter, status int, items any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(items); err != nil {
		slog.Error("write JSON response", "error", err)
	}
}