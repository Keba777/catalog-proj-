package m_product

import (
	"cloud.google.com/go/spanner"
)

type Model struct{}

func NewModel() *Model {
	return &Model{}
}

func (m *Model) InsertMut(id string, data map[string]interface{}) *spanner.Mutation {
	data[ProductID] = id
	return spanner.InsertOrUpdateMap(Table, data)
}

func (m *Model) UpdateMut(id string, data map[string]interface{}) *spanner.Mutation {
	data[ProductID] = id
	return spanner.UpdateMap(Table, data)
}
