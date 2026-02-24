package product

import (
	"context"
	deactivate_product "product-catalog-service/internal/app/product/usecases/deactivate_product"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) DeactivateProduct(ctx context.Context, req *productv1.DeactivateProductRequest) (*productv1.DeactivateProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, invalidArgument("product_id required")
	}
	if err := h.commands.DeactivateProduct.Execute(ctx, deactivate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.DeactivateProductReply{}, nil
}
