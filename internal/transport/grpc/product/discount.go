package product

import (
	"context"
	remove_discount "product-catalog-service/internal/app/product/usecases/remove_discount"
	productv1 "product-catalog-service/proto/product/v1"
)

func (h *Handler) ApplyDiscount(ctx context.Context, req *productv1.ApplyDiscountRequest) (*productv1.ApplyDiscountReply, error) {
	if err := validateApplyDiscountRequest(req); err != nil {
		return nil, err
	}
	if err := h.commands.ApplyDiscount.Execute(ctx, toApplyDiscountRequest(req)); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.ApplyDiscountReply{}, nil
}

func validateApplyDiscountRequest(req *productv1.ApplyDiscountRequest) error {
	if req == nil || req.ProductId == "" {
		return invalidArgument("product_id required")
	}
	if req.Percent < 0 || req.Percent > 100 {
		return invalidArgument("percent must be 0-100")
	}
	if req.EndTimeUnixNanos <= req.StartTimeUnixNanos {
		return invalidArgument("end_time must be after start_time")
	}
	return nil
}

func (h *Handler) RemoveDiscount(ctx context.Context, req *productv1.RemoveDiscountRequest) (*productv1.RemoveDiscountReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, invalidArgument("product_id required")
	}
	if err := h.commands.RemoveDiscount.Execute(ctx, remove_discount.Request{ProductID: req.ProductId}); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.RemoveDiscountReply{}, nil
}
