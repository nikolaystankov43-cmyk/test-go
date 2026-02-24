package spanner

import (
	"context"
	"product-catalog-service/internal/commitplan"

	"cloud.google.com/go/spanner"
)

type spannerMutation struct {
	m *spanner.Mutation
}

func (s spannerMutation) ApplyInTx(tx interface{}) error {
	spanTx, ok := tx.(*spanner.ReadWriteTransaction)
	if !ok {
		panic("spanner driver: tx must be *spanner.ReadWriteTransaction")
	}
	return spanTx.BufferWrite([]*spanner.Mutation{s.m})
}

func Mutation(m *spanner.Mutation) commitplan.Mutation {
	if m == nil {
		return nil
	}
	return spannerMutation{m: m}
}

type Driver struct {
	client *spanner.Client
}

func NewDriver(client *spanner.Client) *Driver {
	return &Driver{client: client}
}

func (d *Driver) Apply(ctx context.Context, plan *commitplan.Plan) error {
	_, err := d.client.ReadWriteTransaction(ctx, func(ctx context.Context, tx *spanner.ReadWriteTransaction) error {
		for _, mut := range plan.Mutations() {
			sm, ok := mut.(spannerMutation)
			if !ok {
				panic("spanner driver: all mutations must be from this package")
			}
			if err := tx.BufferWrite([]*spanner.Mutation{sm.m}); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}
