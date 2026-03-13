package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tucredito/credit-service/internal/domain"
)

type CreditRepo struct {
	pool *pgxpool.Pool
}

func NewCreditRepo(pool *pgxpool.Pool) *CreditRepo {
	return &CreditRepo{pool: pool}
}

func (r *CreditRepo) Create(ctx context.Context, input domain.CreateCreditInput) (*domain.Credit, error) {
	var c domain.Credit
	err := r.pool.QueryRow(ctx,
		`INSERT INTO credits (client_id, bank_id, min_payment, max_payment, term_months, credit_type)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status`,
		input.ClientID, input.BankID, input.MinPayment, input.MaxPayment, input.TermMonths, input.CreditType,
	).Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CreditRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	var c domain.Credit
	err := r.pool.QueryRow(ctx,
		`SELECT id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status
		 FROM credits WHERE id = $1`, id,
	).Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CreditRepo) List(ctx context.Context, limit, offset int) ([]*domain.Credit, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status
		 FROM credits ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Credit
	for rows.Next() {
		var c domain.Credit
		if err := rows.Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *CreditRepo) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status
		 FROM credits WHERE client_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Credit
	for rows.Next() {
		var c domain.Credit
		if err := rows.Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *CreditRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) (*domain.Credit, error) {
	var c domain.Credit
	err := r.pool.QueryRow(ctx,
		`UPDATE credits SET status = $2 WHERE id = $1
		 RETURNING id, client_id, bank_id, min_payment, max_payment, term_months, credit_type, created_at, status`,
		id, status,
	).Scan(&c.ID, &c.ClientID, &c.BankID, &c.MinPayment, &c.MaxPayment, &c.TermMonths, &c.CreditType, &c.CreatedAt, &c.Status)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CreditRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM credits WHERE id = $1`, id)
	return err
}
