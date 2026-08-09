package store_test

import (
	"PVZService/internal/models"
	"PVZService/internal/store"
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
)

func TestFullScenario(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	st, err := store.New(ctx, url)
	if err != nil {
		t.Skipf("db unavailable: %v", err)
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open cleanup db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	var pvzID, receptionID string
	t.Cleanup(func() {
		db.Exec(`DELETE FROM products WHERE reception_id = $1`, receptionID)
		db.Exec(`DELETE FROM receptions WHERE pvz_id = $1`, pvzID)
		db.Exec(`DELETE FROM pvz WHERE id = $1`, pvzID)
	})

	pvz, err := st.CreatePVZ(ctx, "Москва")
	if err != nil {
		t.Fatalf("create pvz: %v", err)
	}
	pvzID = pvz.ID.String()

	rec, err := st.CreateReception(ctx, pvz.ID)
	if err != nil {
		t.Fatalf("create reception: %v", err)
	}
	if rec.Status != "in_progress" {
		t.Fatalf("want in_progress got %q", rec.Status)
	}
	receptionID = rec.ID.String()

	if _, err := st.CreateReception(ctx, pvz.ID); !errors.Is(err, store.ErrReceptionAlreadyOpen) {
		t.Fatalf("want ErrReceptionAlreadyOpen got %v ", err)
	}

	for i := 0; i < 3; i++ {
		if _, err := st.AddProduct(ctx, "обувь", pvz.ID); err != nil {
			t.Fatalf("add product %d: %v", i, err)
		}
	}
	for i := 0; i < 3; i++ {
		if err := st.DeleteLastProduct(ctx, pvz.ID); err != nil {
			t.Fatalf("delete last: %v", err)
		}
	}
	if err := st.DeleteLastProduct(ctx, pvz.ID); !errors.Is(err, store.ErrNoProducts) {
		t.Fatalf("want ErrNoProducts got %v", err)
	}

	//Добавляем 50 товаров
	types := []string{"электроника", "одежда", "обувь"}
	for i := 0; i < 50; i++ {
		if _, err := st.AddProduct(ctx, types[i%3], pvz.ID); err != nil {
			t.Fatalf("add product %d: %v", i, err)
		}
	}

	closed, err := st.CloseLastReception(ctx, pvz.ID)
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if closed.Status != "close" {
		t.Fatalf("want close got %q", closed.Status)
	}

	if _, err := st.AddProduct(ctx, "одежда", pvz.ID); !errors.Is(err, store.ErrNoOpenReception) {
		t.Fatalf("want ErrNoOpenReception got %v", err)
	}

	list, err := st.ListPVZ(ctx, 1, 100, nil, nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var found *models.PVZWithReceptions
	for i := range list {
		if list[i].PVZ.ID == pvz.ID {
			found = &list[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("pvz %s not found in list", pvz.ID)
	}
	if len(found.Receptions) != 1 {
		t.Fatalf("want 1 reception got %d", len(found.Receptions))
	}
	if found.Receptions[0].Reception.Status != "close" {
		t.Fatalf("want close got %q", found.Receptions[0].Reception.Status)
	}
	if len(found.Receptions[0].Products) != 50 {
		t.Fatalf("want 50 products got %d", len(found.Receptions[0].Products))
	}
}
