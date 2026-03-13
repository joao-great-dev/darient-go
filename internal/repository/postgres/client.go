package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tucredito/credit-service/internal/domain"
)

type ClientRepo struct {
	pool *pgxpool.Pool
}

func NewClientRepo(pool *pgxpool.Pool) *ClientRepo {
	return &ClientRepo{pool: pool}
}

func (r *ClientRepo) Create(ctx context.Context, input domain.CreateClientInput) (*domain.Client, error) {
	var c domain.Client
	err := r.pool.QueryRow(ctx,
		`INSERT INTO clients (full_name, email, birth_date, country)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, full_name, email, birth_date, country, created_at`,
		input.FullName, input.Email, input.BirthDate, input.Country,
	).Scan(&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	var c domain.Client
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, birth_date, country, created_at FROM clients WHERE id = $1`, id,
	).Scan(&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepo) List(ctx context.Context, limit, offset int) ([]*domain.Client, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, full_name, email, birth_date, country, created_at FROM clients ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Client
	for rows.Next() {
		var c domain.Client
		if err := rows.Scan(&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *ClientRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateClientInput) (*domain.Client, error) {
	// Build dynamic update; for simplicity we do full replace if any field set
	q := `UPDATE clients SET full_name = COALESCE($2, full_name), email = COALESCE($3, email),
		  birth_date = COALESCE($4, birth_date), country = COALESCE($5, country)
		  WHERE id = $1
		  RETURNING id, full_name, email, birth_date, country, created_at`
	var c domain.Client
	err := r.pool.QueryRow(ctx, q, id, input.FullName, input.Email, input.BirthDate, input.Country).
		Scan(&c.ID, &c.FullName, &c.Email, &c.BirthDate, &c.Country, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM clients WHERE id = $1`, id)
	return err
}
