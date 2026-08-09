package handlers

import (
	"PVZService/internal/store"
	"context"
	"net/http"
	"testing"
)

func TestMapStoreError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"already open", store.ErrReceptionAlreadyOpen, http.StatusBadRequest},
		{"no open reception", store.ErrNoOpenReception, http.StatusBadRequest},
		{"no products", store.ErrNoProducts, http.StatusBadRequest},
		{"unknown error", context.DeadlineExceeded, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, _ := mapStoreError(c.err)
			if status != c.want {
				t.Errorf("want %d, got %d", c.want, status)
			}
		})
	}
}
