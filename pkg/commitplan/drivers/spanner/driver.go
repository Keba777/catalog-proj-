package spanner

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"
	"github.com/kaybee/catalog-proj/pkg/commitplan"
)

type Driver struct {
	client *spanner.Client
}

func NewDriver(client *spanner.Client) *Driver {
	return &Driver{client: client}
}

func (d *Driver) Apply(ctx context.Context, plan *commitplan.Plan) error {
	muts := make([]*spanner.Mutation, 0, len(plan.Mutations()))
	for _, m := range plan.Mutations() {
		spannerMut, ok := m.(*spanner.Mutation)
		if !ok {
			return fmt.Errorf("invalid mutation type: expected *spanner.Mutation, got %T", m)
		}
		muts = append(muts, spannerMut)
	}

	if len(muts) == 0 {
		return nil
	}

	_, err := d.client.Apply(ctx, muts)
	return err
}
