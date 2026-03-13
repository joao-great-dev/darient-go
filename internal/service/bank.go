package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/tucredito/credit-service/internal/domain"
	"github.com/tucredito/credit-service/internal/repository"
)

type BankService struct {
	repo repository.BankRepository
}

func NewBankService(repo repository.BankRepository) *BankService {
	return &BankService{repo: repo}
}

func (s *BankService) Create(ctx context.Context, input domain.CreateBankInput) (*domain.Bank, error) {
	return s.repo.Create(ctx, input)
}

func (s *BankService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bank, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *BankService) List(ctx context.Context, limit, offset int) ([]*domain.Bank, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *BankService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBankInput) (*domain.Bank, error) {
	return s.repo.Update(ctx, id, input)
}

func (s *BankService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
