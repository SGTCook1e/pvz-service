package handlers

import (
	"PVZService/internal/models"
	"PVZService/internal/store"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mockStore struct {
	CreatePVZFn          func(ctx context.Context, city string) (models.PVZ, error)
	GetPVZByIDFn         func(ctx context.Context, id uuid.UUID) (models.PVZ, error)
	CreateReceptionFn    func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error)
	AddProductFn         func(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error)
	DeleteLastProductFn  func(ctx context.Context, pvzID uuid.UUID) error
	CloseLastReceptionFn func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error)
	ListPVZFn            func(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error)
}

func (m *mockStore) CreatePVZ(ctx context.Context, city string) (models.PVZ, error) {
	return m.CreatePVZFn(ctx, city)
}

func (m *mockStore) GetPVZByID(ctx context.Context, id uuid.UUID) (models.PVZ, error) {
	return m.GetPVZByIDFn(ctx, id)
}

func (m *mockStore) CreateReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
	return m.CreateReceptionFn(ctx, pvzID)
}

func (m *mockStore) AddProduct(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error) {
	return m.AddProductFn(ctx, productType, pvzID)
}

func (m *mockStore) DeleteLastProduct(ctx context.Context, pvzID uuid.UUID) error {
	return m.DeleteLastProductFn(ctx, pvzID)
}

func (m *mockStore) CloseLastReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
	return m.CloseLastReceptionFn(ctx, pvzID)
}

func (m *mockStore) ListPVZ(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error) {
	return m.ListPVZFn(ctx, page, limit, startDate, endDate)
}

func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func decodeMap(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return m
}

func TestCreatePVZ(t *testing.T) {
	h := &Handler{store: &mockStore{
		CreatePVZFn: func(ctx context.Context, city string) (models.PVZ, error) {
			return models.PVZ{ID: uuid.New(), RegistrationDate: time.Now(), City: city}, nil
		},
	}}

	rr := doRequest(t, http.HandlerFunc(h.CreatePVZ), http.MethodPost, "/pvz", `{"city":"Москва"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", rr.Code)
	}

	rr = doRequest(t, http.HandlerFunc(h.CreatePVZ), http.MethodPost, "/pvz", `{"city":"Воронеж"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}

	h.store = &mockStore{CreatePVZFn: func(_ context.Context, _ string) (models.PVZ, error) {
		return models.PVZ{}, context.DeadlineExceeded
	}}
	rr = doRequest(t, http.HandlerFunc(h.CreatePVZ), http.MethodPost, "/pvz", `{"city":"Москва"}`)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rr.Code)
	}
}

func TestCreateReception(t *testing.T) {
	h := &Handler{store: &mockStore{CreateReceptionFn: func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
		return models.Reception{ID: uuid.New(), DateTime: time.Now(), PvzID: pvzID}, nil
	},
	}}
	rr := doRequest(t, http.HandlerFunc(h.CreateReception), http.MethodPost, "/receptions", `{"pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.CreateReception), http.MethodPost, "/receptions", `{"pvzID":""}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.CreateReception), http.MethodPost, "/receptions", `{"pvzD":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	h.store = &mockStore{CreateReceptionFn: func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
		return models.Reception{}, store.ErrReceptionAlreadyOpen
	}}
	rr = doRequest(t, http.HandlerFunc(h.CreateReception), http.MethodPost, "/receptions", `{"pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
}

func TestAddProduct(t *testing.T) {
	h := &Handler{store: &mockStore{AddProductFn: func(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error) {
		return models.Product{ID: uuid.New(), DateTime: time.Now(), Type: productType, ReceptionID: pvzID}, nil
	},
	}}
	rr := doRequest(t, http.HandlerFunc(h.AddProduct), http.MethodPost, "/products", `{"type":"одежда","pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.AddProduct), http.MethodPost, "/products", `{"type":"одежда","pvzID":""}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.AddProduct), http.MethodPost, "/products", `{"type":"книга","pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.AddProduct), http.MethodPost, "/products", `{"type":"","pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	h.store = &mockStore{AddProductFn: func(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error) {
		return models.Product{}, store.ErrNoOpenReception
	}}
	rr = doRequest(t, http.HandlerFunc(h.AddProduct), http.MethodPost, "/products", `{"type":"одежда","pvzID":"e32f5596-e1ac-4ab1-9cf3-ea2e99504587"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
}

func TestDeleteLastProduct(t *testing.T) {
	h := &Handler{store: &mockStore{DeleteLastProductFn: func(ctx context.Context, pvzID uuid.UUID) error {
		return nil
	},
	}}
	mux := http.NewServeMux()
	mux.Handle("POST /pvz/{pvzId}/delete_last_product", http.HandlerFunc(h.DeleteLastProduct))
	rr := doRequest(t, mux, http.MethodPost, "/pvz/e32f5596-e1ac-4ab1-9cf3-ea2e99504587/delete_last_product", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rr.Code)
	}
	if rr.Body.Len() != 0 {
		t.Fatalf("want empty bocy, got %q", rr.Body.String())
	}
	rr = doRequest(t, mux, http.MethodPost, "/pvz/12/delete_last_product", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	h.store = &mockStore{DeleteLastProductFn: func(ctx context.Context, pvzID uuid.UUID) error {
		return store.ErrNoProducts
	}}
	rr = doRequest(t, mux, http.MethodPost, "/pvz/e32f5596-e1ac-4ab1-9cf3-ea2e99504587/delete_last_product", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
}

func TestCloseLastReception(t *testing.T) {
	h := &Handler{store: &mockStore{CloseLastReceptionFn: func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
		return models.Reception{ID: uuid.New(), DateTime: time.Now(), PvzID: pvzID}, nil
	},
	}}
	mux := http.NewServeMux()
	mux.Handle("POST /pvz/{pvzId}/close_last_reception", http.HandlerFunc(h.CloseLastReception))
	rr := doRequest(t, mux, http.MethodPost, "/pvz/e32f5596-e1ac-4ab1-9cf3-ea2e99504587/close_last_reception", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rr.Code)
	}
	rr = doRequest(t, mux, http.MethodPost, "/pvz/12/close_last_reception", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
	h.store = &mockStore{CloseLastReceptionFn: func(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
		return models.Reception{}, store.ErrNoOpenReception
	}}
	rr = doRequest(t, mux, http.MethodPost, "/pvz/e32f5596-e1ac-4ab1-9cf3-ea2e99504587/close_last_reception", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
}

func TestListPVZ(t *testing.T) {
	var gotPage, gotLimit int
	h := &Handler{store: &mockStore{ListPVZFn: func(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error) {
		gotPage, gotLimit = page, limit
		return []models.PVZWithReceptions{}, nil
	}}}

	rr := doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("want 200 got %d", rr.Code)
	}
	if gotPage != 1 || gotLimit != 10 {
		t.Fatalf("want default page =1 limit=10, go page=%d limit=%d", gotPage, gotLimit)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?page=2&limit=15", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("want 200 got %d", rr.Code)
	}
	if gotPage != 2 || gotLimit != 15 {
		t.Fatalf("want  page =2 limit=15, go page=%d limit=%d", gotPage, gotLimit)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?page=0&limit=15", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?page=abc&limit=15", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?page=2&limit=100", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?page=2&limit=abc", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?startDate=abc", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?endDate=abc", "")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}

	var gotStart, gotEnd *time.Time
	h.store = &mockStore{ListPVZFn: func(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error) {
		gotStart, gotEnd = startDate, endDate
		return []models.PVZWithReceptions{}, nil
	}}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz?startDate=2026-08-01T00:00:00Z&endDate=2026-08-02T00:00:00Z", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("want 200 got %d", rr.Code)
	}
	if gotStart == nil || gotEnd == nil {
		t.Fatal("want non-nil date pointers ")
	}

	h.store = &mockStore{ListPVZFn: func(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error) {
		gotStart, gotEnd = startDate, endDate
		return nil, context.DeadlineExceeded
	}}
	rr = doRequest(t, http.HandlerFunc(h.ListPVZ), http.MethodGet, "/pvz", "")
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 got %d", rr.Code)
	}
}
