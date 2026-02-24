package get_product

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

func (q *Query) Execute(ctx context.Context, productID string) (*Product, error) {
	row, err := q.readModel.GetByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	return &Product{
		ProductID:           row.ProductID,
		Name:                row.Name,
		Description:         row.Description,
		Category:            row.Category,
		BasePriceNum:        row.BasePriceNum,
		BasePriceDenom:      row.BasePriceDenom,
		EffectivePriceNum:   row.EffectivePriceNum,
		EffectivePriceDenom: row.EffectivePriceDenom,
		Status:              row.Status,
	}, nil
}
