package committer

import (
	"context"

	"github.com/kaybee/catalog-proj/pkg/commitplan"
)

// ProductCommitter is a typed wrapper around commitplan.Committer.
type ProductCommitter struct {
	committer commitplan.Committer
}

func NewProductCommitter(c commitplan.Committer) *ProductCommitter {
	return &ProductCommitter{committer: c}
}

func (c *ProductCommitter) Apply(ctx context.Context, plan *commitplan.Plan) error {
	return c.committer.Apply(ctx, plan)
}
