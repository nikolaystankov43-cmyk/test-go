package domain

import "math/big"

type Money struct {
	rat *big.Rat
}

func NewMoneyFromRat(r *big.Rat) Money {
	if r == nil {
		return Money{rat: new(big.Rat)}
	}
	return Money{rat: new(big.Rat).Set(r)}
}

func NewMoneyFromInt64(num, denom int64) Money {
	return Money{rat: new(big.Rat).SetFrac(big.NewInt(num), big.NewInt(denom))}
}

func (m Money) Rat() *big.Rat {
	if m.rat == nil {
		return new(big.Rat)
	}
	return new(big.Rat).Set(m.rat)
}

func (m Money) NumDenom() (num, denom *big.Int) {
	if m.rat == nil {
		return big.NewInt(0), big.NewInt(1)
	}
	return m.rat.Num(), m.rat.Denom()
}

func (m Money) IsZero() bool {
	return m.rat == nil || m.rat.Sign() == 0
}

func (m Money) Cmp(other Money) int {
	if m.rat == nil && other.rat == nil {
		return 0
	}
	if m.rat == nil {
		return -other.rat.Sign()
	}
	if other.rat == nil {
		return m.rat.Sign()
	}
	return m.rat.Cmp(other.rat)
}
