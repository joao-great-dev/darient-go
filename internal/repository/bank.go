package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
)

type BankRepository interface {
	Create(ctx context.Context, input domain.CreateBankInput) (*domain.Bank, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Bank, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateBankInput) (*domain.Bank, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
