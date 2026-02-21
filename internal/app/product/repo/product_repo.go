package repo

import (
	"cloud.google.com/go/spanner"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/models/m_product"
)

type ProductRepo struct {
	model *m_product.Model
}

func NewProductRepo(m *m_product.Model) *ProductRepo {
	return &ProductRepo{model: m}
}

func (r *ProductRepo) InsertMut(p *domain.Product) *spanner.Mutation {
	data := map[string]interface{}{
		m_product.Name:                 p.Name(),
		m_product.Description:          p.Description(),
		m_product.Category:             p.Category(),
		m_product.BasePriceNumerator:   p.BasePrice().Numerator(),
		m_product.BasePriceDenominator: p.BasePrice().Denominator(),
		m_product.Status:               string(p.Status()),
		m_product.CreatedAt:            p.CreatedAt(),
		m_product.UpdatedAt:            p.UpdatedAt(),
	}
	return r.model.InsertMut(p.ID(), data)
}

func (r *ProductRepo) UpdateMut(p *domain.Product) *spanner.Mutation {
	updates := make(map[string]interface{})

	if p.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = p.Name()
	}
	if p.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = p.Description()
	}
	if p.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = p.Category()
	}
	if p.Changes().Dirty(domain.FieldBasePrice) {
		updates[m_product.BasePriceNumerator] = p.BasePrice().Numerator()
		updates[m_product.BasePriceDenominator] = p.BasePrice().Denominator()
	}
	if p.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(p.Status())
	}
	if p.Changes().Dirty(domain.FieldDiscount) {
		if d := p.Discount(); d != nil {
			updates[m_product.DiscountPercent] = d.Percentage()
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			updates[m_product.DiscountPercent] = spanner.NullNumeric{}
			updates[m_product.DiscountStartDate] = spanner.NullTime{}
			updates[m_product.DiscountEndDate] = spanner.NullTime{}
		}
	}
	if p.Changes().Dirty(domain.FieldArchivedAt) {
		updates[m_product.ArchivedAt] = p.ArchivedAt()
	}

	if len(updates) == 0 {
		return nil
	}

	updates[m_product.UpdatedAt] = p.UpdatedAt()
	return r.model.UpdateMut(p.ID(), updates)
}
