package domain

// ChangeTracker tracks fields that have been modified on an aggregate.
type ChangeTracker struct {
	dirtyFields map[string]bool
}

// NewChangeTracker creates a new ChangeTracker.
func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{
		dirtyFields: make(map[string]bool),
	}
}

// Clear resets the dirty fields tracker.
func (ct *ChangeTracker) Clear() {
	ct.dirtyFields = make(map[string]bool)
}

// MarkDirty marks a field as dirty.
func (ct *ChangeTracker) MarkDirty(field string) {
	ct.dirtyFields[field] = true
}

// Dirty checks if a field is dirty.
func (ct *ChangeTracker) Dirty(field string) bool {
	return ct.dirtyFields[field]
}

// Reset clears all dirty flags.
func (ct *ChangeTracker) Reset() {
	ct.dirtyFields = make(map[string]bool)
}

// Fields returns all dirty fields.
func (ct *ChangeTracker) Fields() []string {
	fields := make([]string, 0, len(ct.dirtyFields))
	for f := range ct.dirtyFields {
		fields = append(fields, f)
	}
	return fields
}

// Field constants
const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldBasePrice   = "base_price"
	FieldDiscount    = "discount"
	FieldStatus      = "status"
	FieldArchivedAt  = "archived_at"
)
