package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
)

// CreditRepository defines persistence for credits.
type CreditRepository interface {
	Create(ctx context.Context, input domain.CreateCreditInput) (*domain.Credit, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Credit, error)
	ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) (*domain.Credit, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
