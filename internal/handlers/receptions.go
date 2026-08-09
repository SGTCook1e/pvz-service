package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type createReceptionRequest struct {
	PvzID uuid.UUID `json:"pvzId"`
}

func (h *Handler) CreateReception(w http.ResponseWriter, r *http.Request) {
	var req createReceptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PvzID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "pvzId is required")
		return
	}
	reception, err := h.store.CreateReception(r.Context(), req.PvzID)
	if err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusCreated, reception)
}

func (h *Handler) CloseLastReception(w http.ResponseWriter, r *http.Request) {
	pvzID, err := uuid.Parse(r.PathValue("pvzId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid pvzId")
		return
	}
	reception, err := h.store.CloseLastReception(r.Context(), pvzID)
	if err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, reception)
}
