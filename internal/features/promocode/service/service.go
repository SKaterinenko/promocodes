package promocode_service

import (
	"context"
	"errors"
	"promocode/internal/core/domain"
)

type Service struct {
	repo RepositoryInterface
}

func NewPromocodeService(repo RepositoryInterface) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input *domain.CreateInput) (*domain.Promocode, error) {
	p := &domain.Promocode{
		Code:            input.Code,
		DiscountPercent: input.DiscountPercent,
		ActivationLimit: input.ActivationLimit,
		ExpiresAt:       input.ExpiresAt,
	}

	return s.repo.Create(ctx, p)
}

func (s *Service) GetAll(ctx context.Context) ([]*domain.Promocode, error) {
	return s.repo.GetAll(ctx)
}

func (s *Service) GetById(ctx context.Context, id int) (*domain.Promocode, error) {
	return s.repo.GetById(ctx, id)
}

func (s *Service) Activate(ctx context.Context, input *domain.ActivateInput) error {
	if input.Email == "" {
		return errors.New("email is required")
	}
	if input.Code == "" {
		return errors.New("code is required")
	}

	return s.repo.Activate(ctx, input.Code, input.Email)
}
