package repo

import (
	"context"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/commitplan"
	commitplanspanner "product-catalog-service/internal/commitplan/spanner"
	"product-catalog-service/internal/models/m_product"
	"time"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
)

type ProductRepo struct {
	client *spanner.Client
}

func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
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
		productID            string
		name                 string
		description          string
		category             string
		baseNum              int64
		baseDenom            int64
		discountPercent      spanner.NullInt64
		discountStart        spanner.NullTime
		discountEnd          spanner.NullTime
		status               string
		createdAt            time.Time
		updatedAt            time.Time
		archivedAt           spanner.NullTime
	)
	if err := row.Columns(&productID, &name, &description, &category, &baseNum, &baseDenom, &discountPercent, &discountStart, &discountEnd, &status, &createdAt, &updatedAt, &archivedAt); err != nil {
		return nil, err
	}

	basePrice := domain.NewMoneyFromInt64(baseNum, baseDenom)
	var disc *domain.Discount
	if discountPercent.Valid && discountStart.Valid && discountEnd.Valid {
		d, err := domain.NewDiscount(int(discountPercent.Int64), discountStart.Time, discountEnd.Time)
		if err != nil {
			return nil, err
		}
		disc = &d
	}
	var arch *time.Time
	if archivedAt.Valid {
		arch = &archivedAt.Time
	}
	return domain.ReconstituteProduct(productID, name, description, category, basePrice, disc, domain.ProductStatus(status), createdAt, updatedAt, arch), nil
}

func (r *ProductRepo) InsertMut(p *domain.Product) commitplan.Mutation {
	var discountPercent *int64
	var discountStart, discountEnd *time.Time
	if d := p.Discount(); d != nil {
		pc := int64(d.Percentage())
		discountPercent = &pc
		s, e := d.StartDate(), d.EndDate()
		discountStart, discountEnd = &s, &e
	}
	num, denom := p.BasePrice().NumDenom()
	var archivedAt *time.Time
	if p.ArchivedAt() != nil {
		archivedAt = p.ArchivedAt()
	}
	m := m_product.InsertMut(p.ID(), p.Name(), p.Description(), p.Category(), num.Int64(), denom.Int64(), discountPercent, discountStart, discountEnd, string(p.Status()), p.CreatedAt(), p.UpdatedAt(), archivedAt)
	return commitplanspanner.Mutation(m)
}

func (r *ProductRepo) UpdateMut(p *domain.Product) commitplan.Mutation {
	updates := make(map[string]interface{})
	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = p.Description()
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(p.Status())
	}
	if p.Changes().Dirty(domain.FieldArchivedAt) {
		if t := p.ArchivedAt(); t != nil {
			updates[m_product.ArchivedAt] = *t
		}
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			updates[m_product.DiscountPercent] = int64(d.Percentage())
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			updates[m_product.DiscountPercent] = spanner.NullInt64{}
			updates[m_product.DiscountStartDate] = spanner.NullTime{}
			updates[m_product.DiscountEndDate] = spanner.NullTime{}
		}
	}
	if len(updates) == 0 {
		return nil
	}
	updates[m_product.UpdatedAt] = time.Now()
	return commitplanspanner.Mutation(m_product.UpdateMut(p.ID(), updates))
}
