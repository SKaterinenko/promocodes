package promocode_service

import (
	"context"
	"promocode/internal/core/domain"
)

type RepositoryInterface interface {
	Create(ctx context.Context, p *domain.Promocode) (*domain.Promocode, error)
	GetAll(ctx context.Context) ([]*domain.Promocode, error)
	GetById(ctx context.Context, id int) (*domain.Promocode, error)
	Activate(ctx context.Context, code string, email string) error
}
