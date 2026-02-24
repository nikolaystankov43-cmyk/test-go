package apply_discount

import (
	"context"
	"product-catalog-service/internal/app/product/contracts"
	"product-catalog-service/internal/app/product/domain"
	"product-catalog-service/internal/app/product/usecases/events"
	"product-catalog-service/internal/commitplan"
	"product-catalog-service/pkg/committer"
	"time"
)

type Request struct {
	ProductID  string
	Percent    int
	StartDate  time.Time
	EndDate    time.Time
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

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	p, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if p == nil {
		return domain.ErrProductNotFound
	}
	disc, err := domain.NewDiscount(req.Percent, req.StartDate, req.EndDate)
	if err != nil {
		return err
	}
	now := it.now()
	if err := p.ApplyDiscount(&disc, now); err != nil {
		return err
	}
	plan := commitplan.NewPlan()
	if mut := it.repo.UpdateMut(p); mut != nil {
		plan.Add(mut)
	}
	for _, ev := range p.DomainEvents() {
		en := events.Enrich(ev, now)
		plan.Add(it.outbox.InsertMut(en.EventID, en.EventType, en.AggregateID, en.Payload, en.CreatedAt))
	}
	return it.committer.Apply(ctx, plan)
}
