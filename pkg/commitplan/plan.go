package commitplan

import (
	"context"
)

// Mutation represents a generic database mutation.
type Mutation interface{}

// Plan holds a collection of mutations to be applied atomically.
type Plan struct {
	mutations []Mutation
}

func NewPlan() *Plan {
	return &Plan{}
}

func (p *Plan) Add(mut Mutation) {
	if mut != nil {
		p.mutations = append(p.mutations, mut)
	}
}

func (p *Plan) Mutations() []Mutation {
	return p.mutations
}

// Committer defines the interface for applying a Plan.
type Committer interface {
	Apply(ctx context.Context, plan *Plan) error
}
