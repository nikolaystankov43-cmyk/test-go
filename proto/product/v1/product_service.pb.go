package productv1

type CreateProductRequest struct {
	Name            string
	Description     string
	Category        string
	BasePriceNum    int64
	BasePriceDenom  int64
}

type CreateProductReply struct {
	ProductId string
}

type UpdateProductRequest struct {
	ProductId   string
	Name        string
	Description string
	Category    string
}

type UpdateProductReply struct{}

type ActivateProductRequest struct {
	ProductId string
}

type ActivateProductReply struct{}

type DeactivateProductRequest struct {
	ProductId string
}

type DeactivateProductReply struct{}

type ApplyDiscountRequest struct {
	ProductId          string
	Percent            int32
	StartTimeUnixNanos int64
	EndTimeUnixNanos   int64
}

type ApplyDiscountReply struct{}

type RemoveDiscountRequest struct {
	ProductId string
}

type RemoveDiscountReply struct{}

type ArchiveProductRequest struct {
	ProductId string
}

type ArchiveProductReply struct{}

type GetProductRequest struct {
	ProductId string
}

type GetProductReply struct {
	ProductId           string
	Name                string
	Description         string
	Category            string
	BasePriceNum        int64
	BasePriceDenom      int64
	EffectivePriceNum   int64
	EffectivePriceDenom int64
	Status              string
}

type ListProductsRequest struct {
	Category string
	Status   string
	Limit    int32
	Offset   int32
}

type ListProductsReply struct {
	Products []*GetProductReply
}
