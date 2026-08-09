package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type createPVZRequest struct {
	City string `json:"city"`
}

var allowedCities = map[string]bool{
	"Москва":          true,
	"Санкт-Петербург": true,
	"Казань":          true,
}

func (h *Handler) CreatePVZ(w http.ResponseWriter, r *http.Request) {
	var req createPVZRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.City = strings.TrimSpace(req.City)
	if !allowedCities[req.City] {
		writeError(w, http.StatusBadRequest, "city not allowed")
		return
	}
	pvz, err := h.store.CreatePVZ(r.Context(), req.City)
	if err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusCreated, pvz)
}

func (h *Handler) ListPVZ(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := 1
	limit := 10
	if p := q.Get("page"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil || v < 1 {
			writeError(w, http.StatusBadRequest, "invalid page")
			return
		}
		page = v
	}
	if l := q.Get("limit"); l != "" {
		v, err := strconv.Atoi(l)
		if err != nil || v < 1 || v > 30 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = v
	}

	var start, end *time.Time

	if s := q.Get("startDate"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid startDate")
			return
		}
		start = &t
	}
	if e := q.Get("endDate"); e != "" {
		t, err := time.Parse(time.RFC3339, e)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid endDate")
			return
		}
		end = &t
	}
	res, err := h.store.ListPVZ(r.Context(), page, limit, start, end)
	if err != nil {
		status, msg := mapStoreError(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
