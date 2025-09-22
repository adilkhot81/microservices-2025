package domain

import (
	"errors"
	"strings"
)

type Item struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func (item *Item) Validate() error {
	if strings.TrimSpace(item.Name) == "" {
		return errors.New("field Name cannot be empty")
	}
	if item.Price < 0 {
		return errors.New("field Price cannot be negative")
	}
	return nil
}
