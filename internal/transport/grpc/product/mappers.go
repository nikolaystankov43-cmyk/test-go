package product

import (
	create_product "product-catalog-service/internal/app/product/usecases/create_product"
	update_product "product-catalog-service/internal/app/product/usecases/update_product"
	apply_discount "product-catalog-service/internal/app/product/usecases/apply_discount"
	get_product "product-catalog-service/internal/app/product/queries/get_product"
	list_products "product-catalog-service/internal/app/product/queries/list_products"
	"product-catalog-service/internal/app/product/contracts"
	productv1 "product-catalog-service/proto/product/v1"
	"time"
)

func toCreateProductRequest(req *productv1.CreateProductRequest) create_product.Request {
	out := create_product.Request{
		Name: req.Name, Description: req.Description, Category: req.Category,
		BasePriceNum: req.BasePriceNum, BasePriceDenom: req.BasePriceDenom,
	}
	if out.BasePriceDenom == 0 {
		out.BasePriceDenom = 1
	}
	return out
}

func toUpdateProductRequest(req *productv1.UpdateProductRequest) update_product.Request {
	return update_product.Request{
		ProductID: req.ProductId, Name: req.Name,
		Description: req.Description, Category: req.Category,
	}
}

func toApplyDiscountRequest(req *productv1.ApplyDiscountRequest) apply_discount.Request {
	return apply_discount.Request{
		ProductID:  req.ProductId,
		Percent:    int(req.Percent),
		StartDate:  time.Unix(0, req.StartTimeUnixNanos),
		EndDate:    time.Unix(0, req.EndTimeUnixNanos),
	}
}

func toListProductsFilter(req *productv1.ListProductsRequest) contracts.ListProductsFilter {
	return contracts.ListProductsFilter{
		Category: req.Category, Status: req.Status,
		Limit: int(req.Limit), Offset: int(req.Offset),
	}
}

func toGetProductReply(p *get_product.Product) *productv1.GetProductReply {
	if p == nil {
		return nil
	}
	return &productv1.GetProductReply{
		ProductId:           p.ProductID,
		Name:                p.Name,
		Description:         p.Description,
		Category:            p.Category,
		BasePriceNum:        p.BasePriceNum,
		BasePriceDenom:      p.BasePriceDenom,
		EffectivePriceNum:   p.EffectivePriceNum,
		EffectivePriceDenom: p.EffectivePriceDenom,
		Status:              p.Status,
	}
}

func toListProductsReply(list []list_products.Product) *productv1.ListProductsReply {
	out := make([]*productv1.GetProductReply, len(list))
	for i := range list {
		out[i] = &productv1.GetProductReply{
			ProductId:           list[i].ProductID,
			Name:                list[i].Name,
			Description:         list[i].Description,
			Category:            list[i].Category,
			BasePriceNum:        list[i].BasePriceNum,
			BasePriceDenom:      list[i].BasePriceDenom,
			EffectivePriceNum:   list[i].EffectivePriceNum,
			EffectivePriceDenom: list[i].EffectivePriceDenom,
			Status:              list[i].Status,
		}
	}
	return &productv1.ListProductsReply{Products: out}
}
