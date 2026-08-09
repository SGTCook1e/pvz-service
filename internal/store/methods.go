package store

import (
	"PVZService/internal/models"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

func (s *PostgresStore) CreatePVZ(ctx context.Context, city string) (models.PVZ, error) {
	var p models.PVZ
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO pvz (city) VALUES ($1) RETURNING id,registration_date,city`, city).Scan(
		&p.ID,
		&p.RegistrationDate,
		&p.City,
	)
	if err != nil {
		return models.PVZ{}, err
	}
	return p, nil
}

func (s *PostgresStore) GetPVZByID(ctx context.Context, id uuid.UUID) (models.PVZ, error) {
	var p models.PVZ
	err := s.db.QueryRowContext(ctx,
		`SELECT id,registration_date,city FROM pvz WHERE id=($1)`,
		id,
	).Scan(
		&p.ID,
		&p.RegistrationDate,
		&p.City,
	)
	if err != nil {
		return models.PVZ{}, err
	}
	return p, nil
}

func (s *PostgresStore) CreateReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Reception{}, err
	}
	defer tx.Rollback()

	var existing uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM receptions WHERE status = 'in_progress' AND pvz_id = $1 LIMIT 1`, pvzID).Scan(
		&existing,
	)
	if err == nil {
		return models.Reception{}, ErrReceptionAlreadyOpen
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return models.Reception{}, err
	}
	var r models.Reception
	err = tx.QueryRowContext(ctx,
		`INSERT INTO receptions (pvz_id) VALUES ($1) RETURNING id,date_time,pvz_id,status`, pvzID).Scan(
		&r.ID,
		&r.DateTime,
		&r.PvzID,
		&r.Status,
	)
	if err != nil {
		return models.Reception{}, err
	}
	if err = tx.Commit(); err != nil {
		return models.Reception{}, err
	}
	return r, nil
}

func (s *PostgresStore) AddProduct(ctx context.Context, productType string, pvzID uuid.UUID) (models.Product, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Product{}, err
	}
	defer tx.Rollback()

	var receptionID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM receptions WHERE status = 'in_progress' AND pvz_id = $1 ORDER BY date_time DESC LIMIT 1`, pvzID).Scan(
		&receptionID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Product{}, ErrNoOpenReception
	}
	if err != nil {
		return models.Product{}, err

	}

	var p models.Product
	err = tx.QueryRowContext(ctx,
		`INSERT INTO products (type,reception_id) VALUES ($1,$2) RETURNING id,date_time,type,reception_id`, productType, receptionID).Scan(
		&p.ID,
		&p.DateTime,
		&p.Type,
		&p.ReceptionID,
	)
	if err != nil {
		return models.Product{}, err
	}
	if err = tx.Commit(); err != nil {
		return models.Product{}, err
	}
	return p, nil
}

func (s *PostgresStore) DeleteLastProduct(ctx context.Context, pvzID uuid.UUID) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var receptionID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM receptions WHERE pvz_id = $1 AND status = 'in_progress' ORDER BY date_time DESC LIMIT 1`, pvzID).Scan(
		&receptionID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoOpenReception
	}
	if err != nil {
		return err
	}
	var productID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM products WHERE reception_id = $1 ORDER BY date_time DESC LIMIT 1`, receptionID).Scan(
		&productID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoProducts
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM products WHERE id=$1`, productID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PostgresStore) CloseLastReception(ctx context.Context, pvzID uuid.UUID) (models.Reception, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Reception{}, err
	}
	defer tx.Rollback()
	var receptionID uuid.UUID
	err = tx.QueryRowContext(ctx,
		`SELECT id FROM receptions WHERE pvz_id = $1 AND status = 'in_progress' ORDER BY date_time DESC LIMIT 1`, pvzID).Scan(
		&receptionID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Reception{}, ErrNoOpenReception
	}
	if err != nil {
		return models.Reception{}, err
	}
	var r models.Reception
	err = tx.QueryRowContext(ctx,
		`UPDATE receptions SET status = 'close' WHERE id= $1 RETURNING id,date_time,pvz_id,status`, receptionID).Scan(
		&r.ID,
		&r.DateTime,
		&r.PvzID,
		&r.Status,
	)
	if err != nil {
		return models.Reception{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.Reception{}, err
	}
	return r, nil
}

func (s *PostgresStore) ListPVZ(ctx context.Context, page, limit int, startDate, endDate *time.Time) ([]models.PVZWithReceptions, error) {
	offset := (page - 1) * limit
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, registration_date,city FROM pvz p
	WHERE ($1::timestamptz IS NULL OR EXISTS (
	SELECT 1 FROM receptions r 
	WHERE r.pvz_id = p.id
	AND ($1::timestamptz IS NULL OR r.date_time>=$1)
	AND ($2::timestamptz IS NULL OR r.date_time<=$2)
	))
	ORDER BY registration_date 
	OFFSET $3 LIMIT $4
	`,
		startDate,
		endDate,
		offset,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]models.PVZWithReceptions, 0)
	for rows.Next() {
		var item models.PVZWithReceptions
		if err := rows.Scan(&item.PVZ.ID, &item.PVZ.RegistrationDate, &item.PVZ.City); err != nil {
			return nil, err
		}
		rrows, err := s.db.QueryContext(ctx,
			`SELECT id,date_time,pvz_id,status FROM receptions
		WHERE pvz_id = $1
		AND ($2::timestamptz IS NULL OR date_time>=$2)
		AND ($3::timestamptz IS NULL OR date_time<=$3)
		ORDER BY date_time`,
			item.PVZ.ID,
			startDate,
			endDate)
		if err != nil {
			return nil, err
		}
		item.Receptions = make([]models.ReceptionWithProducts, 0)
		for rrows.Next() {
			var rp models.ReceptionWithProducts
			if err := rrows.Scan(&rp.Reception.ID, &rp.Reception.DateTime, &rp.Reception.PvzID, &rp.Reception.Status); err != nil {
				rrows.Close()
				return nil, err
			}

			rrrows, err := s.db.QueryContext(ctx,
				`SELECT id,date_time,type,reception_id FROM products
			WHERE reception_id = $1
			ORDER BY date_time`, rp.Reception.ID)
			if err != nil {
				return nil, err
			}

			rp.Products = make([]models.Product, 0)
			for rrrows.Next() {
				var p models.Product
				if err := rrrows.Scan(&p.ID, &p.DateTime, &p.Type, &p.ReceptionID); err != nil {
					rrrows.Close()
					return nil, err
				}
				rp.Products = append(rp.Products, p)
			}
			rrrows.Close()

			item.Receptions = append(item.Receptions, rp)
		}

		if err := rrows.Err(); err != nil {
			return nil, err
		}
		rrows.Close()
		res = append(res, item)
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return res, nil
}
