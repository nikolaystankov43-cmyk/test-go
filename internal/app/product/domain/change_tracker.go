package domain

const (
	FieldName        = "name"
	FieldDescription = "description"
	FieldCategory    = "category"
	FieldDiscount    = "discount"
	FieldStatus      = "status"
	FieldArchivedAt  = "archived_at"
)

type ChangeTracker struct {
	dirty map[string]bool
}

func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{dirty: make(map[string]bool)}
}

func (c *ChangeTracker) MarkDirty(field string) { c.dirty[field] = true }
func (c *ChangeTracker) Dirty(field string) bool { return c.dirty[field] }
