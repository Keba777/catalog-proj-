package create_product

import (
	"context"

	"github.com/google/uuid"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/app/product/repo"
	"github.com/kaybee/catalog-proj/internal/pkg/clock"
	"github.com/kaybee/catalog-proj/internal/pkg/committer"
	"github.com/kaybee/catalog-proj/pkg/commitplan"
)

type Request struct {
	Name        string
	Description string
	Category    string
	BasePrice   *domain.Money
}

type Interactor struct {
	clock      clock.Clock
	repo       *repo.ProductRepo
	outboxRepo *repo.OutboxRepo
	committer  *committer.ProductCommitter
}

func NewInteractor(c clock.Clock, r *repo.ProductRepo, o *repo.OutboxRepo, cm *committer.ProductCommitter) *Interactor {
	return &Interactor{
		clock:      c,
		repo:       r,
		outboxRepo: o,
		committer:  cm,
	}
}

func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	// 1. Create aggregate
	pID := uuid.New().String()
	product := domain.NewProduct(pID, req.Name, req.Description, req.Category, req.BasePrice, it.clock.Now())

	// 2. Build commit plan
	plan := commitplan.NewPlan()

	// 3. Get mutations from repository
	if mut := it.repo.InsertMut(product); mut != nil {
		plan.Add(mut)
	}

	// 4. Add outbox events
	for _, event := range product.Events() {
		outboxMut := it.outboxRepo.InsertMut(event, product.ID())
		if outboxMut != nil {
			plan.Add(outboxMut)
		}
	}

	// 5. Apply plan
	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}

	return product.ID(), nil
}
