package repo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/app/product/queries"
	"github.com/kaybee/catalog-proj/internal/models/m_product"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
)

type ProductReadModel struct {
	client *spanner.Client
}

func NewProductReadModel(client *spanner.Client) *ProductReadModel {
	return &ProductReadModel{client: client}
}

func (rm *ProductReadModel) GetProduct(ctx context.Context, id string) (*queries.ProductDTO, error) {
	row, err := rm.client.Single().ReadRow(ctx, m_product.Table, spanner.Key{id}, []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
	})
	if err != nil {
		if spanner.ErrCode(err) == codes.NotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}

	return rm.rowToDTO(row)
}

func (rm *ProductReadModel) ListProducts(ctx context.Context, category string, pageSize int, pageToken string) ([]*queries.ProductDTO, string, error) {
	cols := []string{
		m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
		m_product.BasePriceNumerator, m_product.BasePriceDenominator,
		m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
		m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
	}
	stmt := spanner.NewStatement(fmt.Sprintf("SELECT %s FROM %s WHERE category = @category AND status = 'ACTIVE' LIMIT @limit", strings.Join(cols, ", "), m_product.Table))
	stmt.Params["category"] = category
	stmt.Params["limit"] = pageSize

	iter := rm.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var products []*queries.ProductDTO
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, "", err
		}
		dto, err := rm.rowToDTO(row)
		if err != nil {
			return nil, "", err
		}
		products = append(products, dto)
	}

	return products, "", nil // Simple pagination for now
}

func (rm *ProductReadModel) rowToDTO(row *spanner.Row) (*queries.ProductDTO, error) {
	var id, name, category, status string
	var description spanner.NullString
	var basePriceNum, basePriceDen int64
	var discountPercent spanner.NullNumeric
	var discountStart, discountEnd, archivedAt spanner.NullTime
	var createdAt, updatedAt time.Time

	err := row.Columns(
		&id, &name, &description, &category,
		&basePriceNum, &basePriceDen,
		&discountPercent, &discountStart, &discountEnd,
		&status, &createdAt, &updatedAt, &archivedAt,
	)
	if err != nil {
		return nil, err
	}

	dto := &queries.ProductDTO{
		ID:          id,
		Name:        name,
		Description: description.StringVal,
		Category:    category,
		BasePrice: queries.PriceDTO{
			Numerator:   basePriceNum,
			Denominator: basePriceDen,
			String:      fmt.Sprintf("%.2f", float64(basePriceNum)/float64(basePriceDen)),
		},
		Status:    status,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	if archivedAt.Valid {
		dto.ArchivedAt = &archivedAt.Time
	}

	// Calculate Effective Price
	basePrice := domain.NewMoney(basePriceNum, basePriceDen)
	effectivePrice := basePrice

	if discountPercent.Valid {
		pct := &discountPercent.Numeric
		dto.Discount = &queries.DiscountDTO{
			Percentage: pct,
			StartDate:  discountStart.Time,
			EndDate:    discountEnd.Time,
		}

		discount, _ := domain.NewDiscount(pct, discountStart.Time, discountEnd.Time)
		if discount.IsValidAt(time.Now()) {
			reduction := basePrice.Mul(pct)
			effectivePrice = basePrice.Sub(reduction)
		}
	}

	dto.EffectivePrice = queries.PriceDTO{
		Numerator:   effectivePrice.Numerator(),
		Denominator: effectivePrice.Denominator(),
		String:      effectivePrice.String(),
	}

	return dto, nil
}

// Loader implementation for Usecases
func (rm *ProductReadModel) Load(ctx context.Context, id string) (*domain.Product, error) {
	dto, err := rm.GetProduct(ctx, id)
	if err != nil {
		return nil, err
	}

	var discount *domain.Discount
	if dto.Discount != nil {
		discount, _ = domain.NewDiscount(dto.Discount.Percentage, dto.Discount.StartDate, dto.Discount.EndDate)
	}

	// Reconstitute aggregate
	basePrice := domain.NewMoney(dto.BasePrice.Numerator, dto.BasePrice.Denominator)
	return domain.Reconstitute(
		dto.ID,
		dto.Name,
		dto.Description,
		dto.Category,
		basePrice,
		domain.ProductStatus(dto.Status),
		discount,
		dto.CreatedAt,
		dto.UpdatedAt,
	), nil
}
