package m_outbox

import (
	"cloud.google.com/go/spanner"
)

type Model struct{}

func NewModel() *Model {
	return &Model{}
}

func (m *Model) InsertMut(id string, data map[string]interface{}) *spanner.Mutation {
	data[EventID] = id
	return spanner.InsertMap(Table, data)
}
