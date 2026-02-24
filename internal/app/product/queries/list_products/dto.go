package list_products

type Product struct {
	ProductID           string
	Name                string
	Description         string
	Category            string
	BasePriceNum        int64
	BasePriceDenom      int64
	EffectivePriceNum   int64
	EffectivePriceDenom int64
	Status              string
}
