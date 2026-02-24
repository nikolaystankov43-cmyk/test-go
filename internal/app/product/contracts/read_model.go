package contracts

import "context"

type ProductRow struct {
	ProductID           string
	Name                string
	Description         string
	Category            string
	BasePriceNum        int64
	BasePriceDenom      int64
	DiscountPercent     *int
	DiscountStartNanos  *int64
	DiscountEndNanos    *int64
	Status              string
	CreatedAtNanos      int64
	UpdatedAtNanos      int64
	ArchivedAtNanos     *int64
	EffectivePriceNum   int64
	EffectivePriceDenom int64
}

type ProductReadModel interface {
	GetByID(ctx context.Context, id string) (*ProductRow, error)
	ListProducts(ctx context.Context, filter ListProductsFilter) ([]ProductRow, error)
}

type ListProductsFilter struct {
	Category string
	Status   string 
	Limit    int
	Offset   int
}
