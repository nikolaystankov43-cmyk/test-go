package product

import (
	"context"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductReply, error) {
	if err := validateUpdateRequest(req); err != nil {
		return nil, err
	}
	if err := h.commands.UpdateProduct.Execute(ctx, toUpdateProductRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.UpdateProductReply{}, nil
}

func validateUpdateRequest(req *productv1.UpdateProductRequest) error {
	if req == nil || req.ProductId == "" {
		return invalidArgument("product_id required")
	}
	if req.Name == "" || req.Category == "" {
		return invalidArgument("name and category required")
	}
	return nil
}
