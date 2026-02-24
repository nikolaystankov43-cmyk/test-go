package commitplan

import "context"

type Mutation interface {
	ApplyInTx(tx interface{}) error
}

type Plan struct {
	mutations []Mutation
}

func NewPlan() *Plan {
	return &Plan{mutations: nil}
}

func (p *Plan) Add(mut Mutation) {
	if mut == nil {
		return
	}
	p.mutations = append(p.mutations, mut)
}

func (p *Plan) Mutations() []Mutation {
	if len(p.mutations) == 0 {
		return nil
	}
	out := make([]Mutation, len(p.mutations))
	copy(out, p.mutations)
	return out
}

type Driver interface {
	Apply(ctx context.Context, plan *Plan) error
}
