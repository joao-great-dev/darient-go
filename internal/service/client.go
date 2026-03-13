package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/repository"
)

type ClientService struct {
	repo repository.ClientRepository
}

func NewClientService(repo repository.ClientRepository) *ClientService {
	return &ClientService{repo: repo}
}

func (s *ClientService) Create(ctx context.Context, input domain.CreateClientInput) (*domain.Client, error) {
	return s.repo.Create(ctx, input)
}

func (s *ClientService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Client, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ClientService) List(ctx context.Context, limit, offset int) ([]*domain.Client, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *ClientService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateClientInput) (*domain.Client, error) {
	return s.repo.Update(ctx, id, input)
}

func (s *ClientService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
