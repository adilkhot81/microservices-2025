package application

import "inventory-service/internal/domain"

type ItemServicePort interface {
	AddItem(item domain.Item) (string, error)
	GetItem(id string) (domain.Item, error)
	UpdateItem(item domain.Item) error
	DeleteItem(id string) error
}
