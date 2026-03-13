package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
)

type ClientRepository interface {
	Create(ctx context.Context, input domain.CreateClientInput) (*domain.Client, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Client, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateClientInput) (*domain.Client, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
