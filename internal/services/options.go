package services

import (
	"cloud.google.com/go/spanner"
	"github.com/kaybee/catalog-proj/internal/app/product/repo"
	"github.com/kaybee/catalog-proj/internal/models/m_outbox"
	"github.com/kaybee/catalog-proj/internal/models/m_product"
	"github.com/kaybee/catalog-proj/internal/pkg/clock"
	"github.com/kaybee/catalog-proj/internal/pkg/committer"
	cp_spanner "github.com/kaybee/catalog-proj/pkg/commitplan/drivers/spanner"
)

type Options struct {
	Clock       clock.Clock
	ProductRepo *repo.ProductRepo
	OutboxRepo  *repo.OutboxRepo
	ReadModel   *repo.ProductReadModel
	Committer   *committer.ProductCommitter
}

func NewOptions(client *spanner.Client) *Options {
	c := &clock.RealClock{}
	mProduct := m_product.NewModel()
	mOutbox := m_outbox.NewModel()

	productRepo := repo.NewProductRepo(mProduct)
	outboxRepo := repo.NewOutboxRepo(mOutbox)
	readModel := repo.NewProductReadModel(client)

	driver := cp_spanner.NewDriver(client)
	pCommitter := committer.NewProductCommitter(driver)

	return &Options{
		Clock:       c,
		ProductRepo: productRepo,
		OutboxRepo:  outboxRepo,
		ReadModel:   readModel,
		Committer:   pCommitter,
	}
}
