package remove_discount

import (
	"context"

	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/app/product/repo"
	"github.com/kaybee/catalog-proj/internal/pkg/clock"
	"github.com/kaybee/catalog-proj/internal/pkg/committer"
	"github.com/kaybee/catalog-proj/pkg/commitplan"
)

type Interactor struct {
	clock      clock.Clock
	repo       *repo.ProductRepo
	outboxRepo *repo.OutboxRepo
	committer  *committer.ProductCommitter
	loader     ProductLoader
}

type ProductLoader interface {
	Load(ctx context.Context, id string) (*domain.Product, error)
}

func NewInteractor(c clock.Clock, r *repo.ProductRepo, o *repo.OutboxRepo, cm *committer.ProductCommitter, l ProductLoader) *Interactor {
	return &Interactor{
		clock:      c,
		repo:       r,
		outboxRepo: o,
		committer:  cm,
		loader:     l,
	}
}

func (it *Interactor) Execute(ctx context.Context, id string) error {
	// 1. Load aggregate
	product, err := it.loader.Load(ctx, id)
	if err != nil {
		return err
	}

	// 2. Execute business logic
	if err := product.RemoveDiscount(it.clock.Now()); err != nil {
		return err
	}

	// 3. Build commit plan
	plan := commitplan.NewPlan()

	// 4. Get mutations
	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}

	// 5. Add outbox events
	for _, event := range product.Events() {
		outboxMut := it.outboxRepo.InsertMut(event, product.ID())
		if outboxMut != nil {
			plan.Add(outboxMut)
		}
	}

	// 6. Apply plan
	return it.committer.Apply(ctx, plan)
}
