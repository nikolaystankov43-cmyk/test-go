package domain

import "time"

type Discount struct {
	percent   int
	startDate time.Time
	endDate   time.Time
}

func NewDiscount(percent int, start, end time.Time) (Discount, error) {
	if percent < 0 || percent > 100 {
		return Discount{}, ErrInvalidDiscountPercent
	}
	if !end.After(start) {
		return Discount{}, ErrInvalidDiscountPeriod
	}
	return Discount{percent: percent, startDate: start, endDate: end}, nil
}

func (d Discount) Percentage() int       { return d.percent }
func (d Discount) StartDate() time.Time   { return d.startDate }
func (d Discount) EndDate() time.Time    { return d.endDate }

func (d Discount) IsValidAt(t time.Time) bool {
	return !t.Before(d.startDate) && !t.After(d.endDate)
}
