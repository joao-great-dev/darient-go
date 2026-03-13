package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tucredito/credit-service/internal/domain"
)

type BankRepo struct {
	pool *pgxpool.Pool
}

func NewBankRepo(pool *pgxpool.Pool) *BankRepo {
	return &BankRepo{pool: pool}
}

func (r *BankRepo) Create(ctx context.Context, input domain.CreateBankInput) (*domain.Bank, error) {
	var b domain.Bank
	err := r.pool.QueryRow(ctx,
		`INSERT INTO banks (name, type) VALUES ($1, $2) RETURNING id, name, type`,
		input.Name, input.Type,
	).Scan(&b.ID, &b.Name, &b.Type)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BankRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	var b domain.Bank
	err := r.pool.QueryRow(ctx, `SELECT id, name, type FROM banks WHERE id = $1`, id).
		Scan(&b.ID, &b.Name, &b.Type)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BankRepo) List(ctx context.Context, limit, offset int) ([]*domain.Bank, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, type FROM banks ORDER BY name LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Bank
	for rows.Next() {
		var b domain.Bank
		if err := rows.Scan(&b.ID, &b.Name, &b.Type); err != nil {
			return nil, err
		}
		list = append(list, &b)
	}
	return list, rows.Err()
}

func (r *BankRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBankInput) (*domain.Bank, error) {
	q := `UPDATE banks SET name = COALESCE($2, name), type = COALESCE($3, type) WHERE id = $1 RETURNING id, name, type`
	var b domain.Bank
	err := r.pool.QueryRow(ctx, q, id, input.Name, input.Type).Scan(&b.ID, &b.Name, &b.Type)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BankRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM banks WHERE id = $1`, id)
	return err
}
