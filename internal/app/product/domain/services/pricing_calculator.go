package services

import (
	"math/big"
	"product-catalog-service/internal/app/product/domain"
	"time"
)

func EffectivePrice(base domain.Money, discount *domain.Discount, at time.Time) domain.Money {
	if discount == nil || !discount.IsValidAt(at) {
		return base
	}
	r := base.Rat()
	mult := new(big.Rat).Sub(big.NewRat(1, 1), new(big.Rat).SetFrac64(int64(discount.Percentage()), 100))
	return domain.NewMoneyFromRat(new(big.Rat).Mul(r, mult))
}
