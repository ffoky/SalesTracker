package entities

import "errors"

var (
	ErrItemNotFound   = errors.New("item not found")
	ErrInvalidType    = errors.New("type must be income or expense")
	ErrNegativeAmount = errors.New("amount must be positive")
	ErrEmptyCategory  = errors.New("category must not be empty")
	ErrInvalidDate    = errors.New("occurred_at must be a valid date")
	ErrInvalidGroupBy = errors.New("group_by must be day, week, month or category")
	ErrInvalidSort    = errors.New("invalid sort field")
	ErrInvalidOrder   = errors.New("order must be asc or desc")
)
