package application

import "inventory-service/internal/domain"

type ItemRepoPort interface {
	CreateItem(item domain.Item) (string, error)
	UpdateItem(item domain.Item) error
	GetItemById(id string) (domain.Item, error)
	DeleteItem(id string) error
}
