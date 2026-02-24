package product

import (
	"context"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, invalidArgument("product_id required")
	}
	p, err := h.queries.GetProduct.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	if p == nil {
		return nil, notFound("product not found")
	}
	return toGetProductReply(p), nil
}
