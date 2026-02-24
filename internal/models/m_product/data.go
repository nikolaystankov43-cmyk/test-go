package m_product

import (
	"cloud.google.com/go/spanner"
	"time"
)

type Row struct {
	ProductID            string
	Name                 string
	Description          string
	Category             string
	BasePriceNumerator   int64
	BasePriceDenominator int64
	DiscountPercent      spanner.NullInt64
	DiscountStartDate     spanner.NullTime
	DiscountEndDate       spanner.NullTime
	Status               string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	ArchivedAt           spanner.NullTime
}

func nullableInt64(v *int64) interface{} {
	if v == nil {
		return nil
	}
	return *v
}

func nullableTime(v *time.Time) interface{} {
	if v == nil {
		return nil
	}
	return *v
}

func InsertMut(productID, name, description, category string,
	baseNum, baseDenom int64,
	discountPercent *int64, discountStart, discountEnd *time.Time,
	status string, createdAt, updatedAt time.Time, archivedAt *time.Time,
) *spanner.Mutation {
	return spanner.Insert("products",
		[]string{
			ProductID, Name, Description, Category,
			BasePriceNumerator, BasePriceDenominator,
			DiscountPercent, DiscountStartDate, DiscountEndDate,
			Status, CreatedAt, UpdatedAt, ArchivedAt,
		},
		[]interface{}{
			productID, name, description, category,
			baseNum, baseDenom,
			nullableInt64(discountPercent), nullableTime(discountStart), nullableTime(discountEnd),
			status, createdAt, updatedAt, nullableTime(archivedAt),
		},
	)
}

func UpdateMut(productID string, updates map[string]interface{}) *spanner.Mutation {
	cols := make([]string, 0, len(updates)+1)
	vals := make([]interface{}, 0, len(updates)+1)
	cols = append(cols, ProductID)
	vals = append(vals, productID)
	for k, v := range updates {
		cols = append(cols, k)
		vals = append(vals, v)
	}
	return spanner.Update("products", cols, vals)
}
