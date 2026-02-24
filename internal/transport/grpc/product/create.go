package product

import (
	"context"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductReply, error) {
	if err := validateCreateRequest(req); err != nil {
		return nil, err
	}
	id, err := h.commands.CreateProduct.Execute(ctx, toCreateProductRequest(req))
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.CreateProductReply{ProductId: id}, nil
}

func validateCreateRequest(req *productv1.CreateProductRequest) error {
	if req == nil || req.Name == "" || req.Category == "" {
		return invalidArgument("name and category required")
	}
	if req.BasePriceNum < 0 {
		return invalidArgument("base price must be non-negative")
	}
	return nil
}
