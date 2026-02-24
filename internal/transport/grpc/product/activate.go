package product

import (
	"context"
	activate_product "product-catalog-service/internal/app/product/usecases/activate_product"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) ActivateProduct(ctx context.Context, req *productv1.ActivateProductRequest) (*productv1.ActivateProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, invalidArgument("product_id required")
	}
	if err := h.commands.ActivateProduct.Execute(ctx, activate_product.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.ActivateProductReply{}, nil
}
