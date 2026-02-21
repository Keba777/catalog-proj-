package repo

import (
	"encoding/json"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"
	"github.com/kaybee/catalog-proj/internal/app/product/domain"
	"github.com/kaybee/catalog-proj/internal/models/m_outbox"
)

type OutboxRepo struct {
	model *m_outbox.Model
}

func NewOutboxRepo(m *m_outbox.Model) *OutboxRepo {
	return &OutboxRepo{model: m}
}

func (r *OutboxRepo) InsertMut(event domain.DomainEvent, aggregateID string) *spanner.Mutation {
	payload, _ := json.Marshal(event)

	data := map[string]interface{}{
		m_outbox.EventType:   r.getEventType(event),
		m_outbox.AggregateID: aggregateID,
		m_outbox.Payload:     spanner.NullJSON{Value: payload, Valid: true},
		m_outbox.Status:      m_outbox.StatusPending,
		m_outbox.CreatedAt:   event.OccurredAt(),
	}

	return r.model.InsertMut(uuid.New().String(), data)
}

func (r *OutboxRepo) getEventType(event domain.DomainEvent) string {
	switch event.(type) {
	case *domain.ProductCreatedEvent:
		return "product.created"
	case *domain.ProductUpdatedEvent:
		return "product.updated"
	case *domain.ProductActivatedEvent:
		return "product.activated"
	case *domain.ProductDeactivatedEvent:
		return "product.deactivated"
	case *domain.DiscountAppliedEvent:
		return "product.discount_applied"
	case *domain.DiscountRemovedEvent:
		return "product.discount_removed"
	case *domain.ProductArchivedEvent:
		return "product.archived"
	default:
		return "unknown"
	}
}
