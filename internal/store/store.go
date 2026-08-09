package store

import (
	"PVZService/internal/models"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrReceptionAlreadyOpen = errors.New("reception already open")
var ErrNoOpenReception = errors.New("no open reception")
var ErrNoProducts = errors.New("no products to delete")

type Store interface {
	CreatePVZ(ctx context.Context, city string) (models.PVZ, error)
	GetPVZByID(ctx context.Context, id uuid.UUID) (models.PVZ, error)
	CreateReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error)
	AddProduct(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error)
	DeleteLastProduct(ctx context.Context, pvzID uuid.UUID) error
	CloseLastReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error)
	ListPVZ(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error)
}
