package create_product

import (
	"context"
	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/usecases/events"
	"product-catalog-service/internal/commitplan"
	"product-catalog-service/pkg/committer"
	"time"

	"github.com/google/uuid"
)

type Request struct {
	Name           string
	Description    string
	Category       string
	BasePriceNum   int64
	BasePriceDenom int64
}

type Interactor struct {
	repo      contracts.ProductRepo
	outbox    contracts.OutboxRepo
	committer committer.Applier
	now       func() time.Time
}

func NewInteractor(repo contracts.ProductRepo, outbox contracts.OutboxRepo, c committer.Applier, now func() time.Time) *Interactor {
	return &Interactor{repo: repo, outbox: outbox, committer: c, now: now}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice := domain.NewMoneyFromInt64(req.BasePriceNum, req.BasePriceDenom)
	id := uuid.New().String()
	now := it.now()
	product, err := domain.NewProduct(id, req.Name, req.Description, req.Category, basePrice, now)
	if err != nil {
		return "", err
	}

	plan := commitplan.NewPlan()
	if mut := it.repo.InsertMut(product); mut != nil {
		plan.Add(mut)
	}
	for _, ev := range product.DomainEvents() {
		en := events.Enrich(ev, now)
		plan.Add(it.outbox.InsertMut(en.EventID, en.EventType, en.AggregateID, en.Payload, en.CreatedAt))
	}
	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}
	return product.ID(), nil
}
