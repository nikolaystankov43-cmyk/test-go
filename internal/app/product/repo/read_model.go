package repo

import (
	"context"
	"math/big"
	"product-catalog-service/internal/app/product/contracts"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
)

type ProductReadModel struct {
	client *spanner.Client
	now    func() time.Time
}

func NewProductReadModel(client *spanner.Client, now func() time.Time) *ProductReadModel {
	return &ProductReadModel{client: client, now: now}
}

func (r *ProductReadModel) GetByID(ctx context.Context, id string) (*contracts.ProductRow, error) {
	stmt := spanner.Statement{
		SQL:    "SELECT product_id, name, description, category, base_price_numerator, base_price_denominator, discount_percent, discount_start_date, discount_end_date, status, created_at, updated_at, archived_at FROM products WHERE product_id = @id",
		Params: map[string]interface{}{"id": id},
	}
	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()
	row, err := iter.Next()
	if err == iterator.Done {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var (
		productID       string
		name            string
		description     string
		category        string
		baseNum         int64
		baseDenom       int64
		discountPercent spanner.NullInt64
		discountStart   spanner.NullTime
		discountEnd     spanner.NullTime
		status          string
		createdAt       time.Time
		updatedAt       time.Time
		archivedAt      spanner.NullTime
	)
	if err := row.Columns(&productID, &name, &description, &category, &baseNum, &baseDenom, &discountPercent, &discountStart, &discountEnd, &status, &createdAt, &updatedAt, &archivedAt); err != nil {
		return nil, err
	}
	effNum, effDenom := effectivePrice(baseNum, baseDenom, discountPercent, discountStart, discountEnd, r.now())
	var discPercent *int
	var startNanos, endNanos *int64
	if discountPercent.Valid {
		p := int(discountPercent.Int64)
		discPercent = &p
	}
	if discountStart.Valid {
		n := discountStart.Time.UnixNano()
		startNanos = &n
	}
	if discountEnd.Valid {
		n := discountEnd.Time.UnixNano()
		endNanos = &n
	}
	var archNanos *int64
	if archivedAt.Valid {
		n := archivedAt.Time.UnixNano()
		archNanos = &n
	}
	return &contracts.ProductRow{
		ProductID:          productID,
		Name:               name,
		Description:        description,
		Category:          category,
		BasePriceNum:       baseNum,
		BasePriceDenom:     baseDenom,
		DiscountPercent:   discPercent,
		DiscountStartNanos: startNanos,
		DiscountEndNanos:   endNanos,
		Status:             status,
		CreatedAtNanos:     createdAt.UnixNano(),
		UpdatedAtNanos:     updatedAt.UnixNano(),
		ArchivedAtNanos:    archNanos,
		EffectivePriceNum:  effNum,
		EffectivePriceDenom: effDenom,
	}, nil
}

func (r *ProductReadModel) ListProducts(ctx context.Context, filter contracts.ListProductsFilter) ([]contracts.ProductRow, error) {
	sql := "SELECT product_id, name, description, category, base_price_numerator, base_price_denominator, discount_percent, discount_start_date, discount_end_date, status, created_at, updated_at, archived_at FROM products WHERE 1=1"
	params := map[string]interface{}{}
	if filter.Category != "" {
		sql += " AND category = @category"
		params["category"] = filter.Category
	}
	if filter.Status != "" {
		sql += " AND status = @status"
		params["status"] = filter.Status
	} else {
		sql += " AND status != 'archived'"
	}
	sql += " ORDER BY created_at DESC LIMIT @limit OFFSET @offset"
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	params["limit"] = limit
	params["offset"] = filter.Offset

	stmt := spanner.Statement{SQL: sql, Params: params}
	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()
	now := r.now()
	var out []contracts.ProductRow
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var (
			productID       string
			name            string
			description     string
			category        string
			baseNum         int64
			baseDenom       int64
			discountPercent spanner.NullInt64
			discountStart   spanner.NullTime
			discountEnd     spanner.NullTime
			status          string
			createdAt       time.Time
			updatedAt       time.Time
			archivedAt      spanner.NullTime
		)
		if err := row.Columns(&productID, &name, &description, &category, &baseNum, &baseDenom, &discountPercent, &discountStart, &discountEnd, &status, &createdAt, &updatedAt, &archivedAt); err != nil {
			return nil, err
		}
		effNum, effDenom := effectivePrice(baseNum, baseDenom, discountPercent, discountStart, discountEnd, now)
		var discPercent *int
		var startNanos, endNanos *int64
		if discountPercent.Valid {
			p := int(discountPercent.Int64)
			discPercent = &p
		}
		if discountStart.Valid {
			n := discountStart.Time.UnixNano()
			startNanos = &n
		}
		if discountEnd.Valid {
			n := discountEnd.Time.UnixNano()
			endNanos = &n
		}
		var archNanos *int64
		if archivedAt.Valid {
			n := archivedAt.Time.UnixNano()
			archNanos = &n
		}
		out = append(out, contracts.ProductRow{
			ProductID:           productID,
			Name:                name,
			Description:         description,
			Category:            category,
			BasePriceNum:        baseNum,
			BasePriceDenom:      baseDenom,
			DiscountPercent:     discPercent,
			DiscountStartNanos:  startNanos,
			DiscountEndNanos:    endNanos,
			Status:              status,
			CreatedAtNanos:      createdAt.UnixNano(),
			UpdatedAtNanos:      updatedAt.UnixNano(),
			ArchivedAtNanos:     archNanos,
			EffectivePriceNum:   effNum,
			EffectivePriceDenom: effDenom,
		})
	}
	return out, nil
}

func effectivePrice(baseNum, baseDenom int64, discountPercent spanner.NullInt64, discountStart, discountEnd spanner.NullTime, now time.Time) (num, denom int64) {
	base := new(big.Rat).SetFrac(big.NewInt(baseNum), big.NewInt(baseDenom))
	if !discountPercent.Valid || !discountStart.Valid || !discountEnd.Valid {
		return base.Num().Int64(), base.Denom().Int64()
	}
	if now.Before(discountStart.Time) || now.After(discountEnd.Time) {
		return base.Num().Int64(), base.Denom().Int64()
	}
	mult := new(big.Rat).Sub(big.NewRat(1, 1), new(big.Rat).SetFrac64(discountPercent.Int64, 100))
	eff := new(big.Rat).Mul(base, mult)
	return eff.Num().Int64(), eff.Denom().Int64()
}
