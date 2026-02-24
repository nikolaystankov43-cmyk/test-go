package product

import (
	"context"
	archive_product "product-catalog-service/internal/app/product/usecases/archive_product"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) ArchiveProduct(ctx context.Context, req *productv1.ArchiveProductRequest) (*productv1.ArchiveProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, invalidArgument("product_id required")
	}
	if err := h.commands.ArchiveProduct.Execute(ctx, archive_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.ArchiveProductReply{}, nil
}
