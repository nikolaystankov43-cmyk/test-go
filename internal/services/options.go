package services

import (
	"context"
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	deactivate_product "product-catalog-service/internal/app/product/usecases/deactivate_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	remove_discount "product-catalog-service/internal/app/product/usecases/remove_discount"
	archive_product "product-catalog-service/internal/app/product/usecases/archive_product"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	list_products "product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/repo"
	"product-catalog-service/internal/commitplan"
	commitplanspanner "product-catalog-service/internal/commitplan/spanner"
	"product-catalog-service/pkg/clock"
	"product-catalog-service/internal/transport/grpc/product"
	"time"

	"cloud.google.com/go/spanner"
)

type Options struct {
	SpannerClient *spanner.Client
	Now           func() time.Time
}

func ProductHandler(opts Options) *product.Handler {
	if opts.Now == nil {
		opts.Now = clock.System()
	}
	planDriver := commitplanspanner.NewDriver(opts.SpannerClient)
	applier := &commitPlanApplier{driver: planDriver}
	productRepo := repo.NewProductRepo(opts.SpannerClient)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewProductReadModel(opts.SpannerClient, opts.Now)

	commands := product.Commands{
		CreateProduct:     create_product.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		UpdateProduct:     update_product.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		ActivateProduct:   activate_product.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		DeactivateProduct: deactivate_product.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		ApplyDiscount:    apply_discount.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		RemoveDiscount:   remove_discount.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
		ArchiveProduct:   archive_product.NewInteractor(productRepo, outboxRepo, applier, opts.Now),
	}
	queries := product.Queries{
		GetProduct:  get_product.NewQuery(readModel),
		ListProducts: list_products.NewQuery(readModel),
	}
	return product.NewHandler(commands, queries)
}

type commitPlanApplier struct {
	driver *commitplanspanner.Driver
}

func (c *commitPlanApplier) Apply(ctx context.Context, plan *commitplan.Plan) error {
	return c.driver.Apply(ctx, plan)
}
