package handlers

import (
	"PVZService/internal/store"
	"encoding/json"
	"errors"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"message": msg})
}

func mapStoreError(err error) (int, string) {
	switch {
	case errors.Is(err, store.ErrReceptionAlreadyOpen), errors.Is(err, store.ErrNoOpenReception), errors.Is(err, store.ErrNoProducts):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal error"
	}
}
