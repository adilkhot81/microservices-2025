package application

import (
	"errors"
	application "inventory-service/internal/application/ports"
	"inventory-service/internal/domain"
)

type InventoryService struct {
	repo application.ItemRepoPort
}

func NewInventoryService(repo application.ItemRepoPort) application.ItemServicePort {
	return &InventoryService{repo: repo}
}

// AddItem implements application.ItemServicePort.
func (i *InventoryService) AddItem(item domain.Item) (string, error) {
	err := item.Validate()
	if err != nil {
		return "", err
	}
	return i.repo.CreateItem(item)
}

// DeleteItem implements application.ItemServicePort.
func (i *InventoryService) DeleteItem(id string) error {
	if id == "" {
		return errors.New("ID cannot be empty")
	}
	return i.repo.DeleteItem(id)
}

// GetItem implements application.ItemServicePort.
func (i *InventoryService) GetItem(id string) (domain.Item, error) {
	if id == "" {
		return domain.Item{}, errors.New("Id cannot be empty")
	}
	return i.repo.GetItemById(id)
}

// UpdateItem implements application.ItemServicePort.
func (i *InventoryService) UpdateItem(item domain.Item) error {
	err := item.Validate()
	if err != nil {
		return err
	}
	return i.repo.UpdateItem(item)

}
