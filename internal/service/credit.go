package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/repository"
)

type CreditService struct {
	repo repository.CreditRepository
}

func NewCreditService(repo repository.CreditRepository) *CreditService {
	return &CreditService{repo: repo}
}

func (s *CreditService) Create(ctx context.Context, input domain.CreateCreditInput) (*domain.Credit, error) {
	return s.repo.Create(ctx, input)
}

func (s *CreditService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Credit, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CreditService) List(ctx context.Context, limit, offset int) ([]*domain.Credit, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *CreditService) ListByClientID(ctx context.Context, clientID uuid.UUID, limit, offset int) ([]*domain.Credit, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListByClientID(ctx, clientID, limit, offset)
}

func (s *CreditService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.CreditStatus) (*domain.Credit, error) {
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *CreditService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
