package product

import (
	productv1 "product-catalog-service/proto/product/v1"
)

type Handler struct {
	productv1.UnimplementedProductServiceServer
	commands Commands
	queries  Queries
}

type Commands struct {
	CreateProduct    CreateProductCommand
	UpdateProduct    UpdateProductCommand
	ActivateProduct  ActivateProductCommand
	DeactivateProduct DeactivateProductCommand
	ApplyDiscount    ApplyDiscountCommand
	RemoveDiscount   RemoveDiscountCommand
	ArchiveProduct   ArchiveProductCommand
}

type Queries struct {
	GetProduct  GetProductQuery
	ListProducts ListProductsQuery
}

func NewHandler(commands Commands, queries Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}
