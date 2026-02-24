package product

import (
	"context"
	"product-catalog-service/internal/app/product/contracts"
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	deactivate_product "product-catalog-service/internal/app/product/usecases/deactivate_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	remove_discount "product-catalog-service/internal/app/product/usecases/remove_discount"
	archive_product "product-catalog-service/internal/app/product/usecases/archive_product"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	list_products "product-catalog-service/internal/app/product/queries/list_products"
	productv1 "product-catalog-service/proto/product/v1"
)

type CreateProductCommand interface {
	Execute(ctx context.Context, req create_product.Request) (string, error)
}
type UpdateProductCommand interface {
	Execute(ctx context.Context, req update_product.Request) error
}
type ActivateProductCommand interface {
	Execute(ctx context.Context, req activate_product.Request) error
}
type DeactivateProductCommand interface {
	Execute(ctx context.Context, req deactivate_product.Request) error
}
type ApplyDiscountCommand interface {
	Execute(ctx context.Context, req apply_discount.Request) error
}
type RemoveDiscountCommand interface {
	Execute(ctx context.Context, req remove_discount.Request) error
}
type ArchiveProductCommand interface {
	Execute(ctx context.Context, req archive_product.Request) error
}

type GetProductQuery interface {
	Execute(ctx context.Context, productID string) (*get_product.Product, error)
}
type ListProductsQuery interface {
	Execute(ctx context.Context, filter contracts.ListProductsFilter) ([]list_products.Product, error)
}

var _ productv1.ProductServiceServer = (*Handler)(nil)
