package contracts

import (
	"context"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/commitplan"
)

type ProductRepo interface {
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(p *domain.Product) commitplan.Mutation
	UpdateMut(p *domain.Product) commitplan.Mutation
}
