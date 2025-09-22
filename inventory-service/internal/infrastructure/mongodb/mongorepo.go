package mongodb_adapter

import (
	application "inventory-service/internal/application/ports"
	"inventory-service/internal/domain"

	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRepo struct {
	client mongo.Client
}

func NewMongoRepo(client mongo.Client) application.ItemRepoPort {
	return &MongoRepo{client: client}
}

// CreateItem implements application.ItemRepoPort.
func (m *MongoRepo) CreateItem(item domain.Item) (string, error) {
	panic("unimplemented")
}

// DeleteItem implements application.ItemRepoPort.
func (m *MongoRepo) DeleteItem(id string) error {
	panic("unimplemented")
}

// GetItemById implements application.ItemRepoPort.
func (m *MongoRepo) GetItemById(id string) (domain.Item, error) {
	panic("unimplemented")
}

// UpdateItem implements application.ItemRepoPort.
func (m *MongoRepo) UpdateItem(item domain.Item) error {
	panic("unimplemented")
}
