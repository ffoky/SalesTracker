package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ItemType string

const (
	ItemIncome  ItemType = "income"
	ItemExpense ItemType = "expense"
)

type Item struct {
	ID         uuid.UUID
	Type       ItemType
	Amount     float64
	Category   string
	OccurredAt time.Time
	Note       string
	CreatedAt  time.Time
}

func NewItem(itemType ItemType, amount float64, category string, occurredAt time.Time, note string) (*Item, error) {
	item := &Item{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
	}
	if err := item.SetFields(itemType, amount, category, occurredAt, note); err != nil {
		return nil, err
	}
	return item, nil
}

func (i *Item) SetFields(itemType ItemType, amount float64, category string, occurredAt time.Time, note string) error {
	if err := validateType(itemType); err != nil {
		return fmt.Errorf("item: %w", err)
	}
	if err := validateAmount(amount); err != nil {
		return fmt.Errorf("item: %w", err)
	}
	if err := validateCategory(category); err != nil {
		return fmt.Errorf("item: %w", err)
	}
	if err := validateOccurredAt(occurredAt); err != nil {
		return fmt.Errorf("item: %w", err)
	}

	i.Type = itemType
	i.Amount = amount
	i.Category = category
	i.OccurredAt = occurredAt.UTC()
	i.Note = note
	return nil
}

func validateType(itemType ItemType) error {
	switch itemType {
	case ItemIncome, ItemExpense:
		return nil
	default:
		return ErrInvalidType
	}
}

func validateAmount(amount float64) error {
	if amount <= 0 {
		return ErrNegativeAmount
	}
	return nil
}

func validateCategory(category string) error {
	if category == "" {
		return ErrEmptyCategory
	}
	return nil
}

func validateOccurredAt(occurredAt time.Time) error {
	if occurredAt.IsZero() {
		return ErrInvalidDate
	}
	return nil
}
