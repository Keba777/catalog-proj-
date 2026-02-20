package contracts

import (
	"context"

	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/app/product/queries"
)

type ReadModel interface {
	GetProduct(ctx context.Context, id string) (*queries.ProductDTO, error)
	ListProducts(ctx context.Context, category string, pageSize int, pageToken string) ([]*queries.ProductDTO, string, error)
}

type ProductLoader interface {
	Load(ctx context.Context, id string) (*domain.Product, error)
}
