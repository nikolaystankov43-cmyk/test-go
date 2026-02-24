package list_products

import (
	"context"
	"product-catalog-service/internal/app/product/contracts"
)

type Query struct {
	readModel contracts.ProductReadModel
}

func NewQuery(rm contracts.ProductReadModel) *Query {
	return &Query{readModel: rm}
}

func (q *Query) Execute(ctx context.Context, filter contracts.ListProductsFilter) ([]Product, error) {
	rows, err := q.readModel.ListProducts(ctx, filter)
	if err != nil {
		return nil, err
	}
	out := make([]Product, len(rows))
	for i := range rows {
		out[i] = Product{
			ProductID:           rows[i].ProductID,
			Name:                rows[i].Name,
			Description:        rows[i].Description,
			Category:           rows[i].Category,
			BasePriceNum:       rows[i].BasePriceNum,
			BasePriceDenom:     rows[i].BasePriceDenom,
			EffectivePriceNum:   rows[i].EffectivePriceNum,
			EffectivePriceDenom: rows[i].EffectivePriceDenom,
			Status:             rows[i].Status,
		}
	}
	return out, nil
}
