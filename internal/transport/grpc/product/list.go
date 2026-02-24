package product

import (
	"context"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsReply, error) {
	list, err := h.queries.ListProducts.Execute(ctx, toListProductsFilter(req))
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return toListProductsReply(list), nil
}
