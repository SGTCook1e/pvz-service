package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type addProductRequest struct {
	Type  string    `json:"type"`
	PvzID uuid.UUID `json:"pvzId"`
}

var allowedProductTypes = map[string]bool{
	"электроника": true,
	"одежда":      true,
	"обувь":       true,
}

func (h *Handler) AddProduct(w http.ResponseWriter, r *http.Request) {
	var req addProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PvzID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "pvzId is required")
		return
	}
	if !allowedProductTypes[req.Type] {
		writeError(w, http.StatusBadRequest, "invalid product type")
		return
	}

	product, err := h.store.AddProduct(r.Context(), req.Type, req.PvzID)
	if err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusCreated, product)
}

func (h *Handler) DeleteLastProduct(w http.ResponseWriter, r *http.Request) {
	pvzID, err := uuid.Parse(r.PathValue("pvzId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid pvzId")
		return
	}

	if err := h.store.DeleteLastProduct(r.Context(), pvzID); err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	w.WriteHeader(http.StatusOK)
}
