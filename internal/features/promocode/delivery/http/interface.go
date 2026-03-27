package promocode_http

import (
	"context"
	"promocode/internal/core/domain"
)

type PromocodeService interface {
	Create(ctx context.Context, input *domain.CreateInput) (*domain.Promocode, error)
	GetAll(ctx context.Context) ([]*domain.Promocode, error)
	GetById(ctx context.Context, id int) (*domain.Promocode, error)
	Activate(ctx context.Context, input *domain.ActivateInput) error
}
