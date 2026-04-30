package postgres

import (
	"strings"
	"time"

	"SalesTracker/internal/domain/entities"
)

const (
	defaultLimit = 1000
	orderAsc     = "ASC"
	orderDesc    = "DESC"
)

var sortColumns = map[string]string{
	"":            "occurred_at",
	"occurred_at": "occurred_at",
	"amount":      "amount",
	"category":    "category",
	"type":        "type",
	"created_at":  "created_at",
}

func orderClause(sort, order string) (string, error) {
	column, ok := sortColumns[sort]
	if !ok {
		return "", entities.ErrInvalidSort
	}

	var direction string
	switch strings.ToUpper(order) {
	case "", orderDesc:
		direction = orderDesc
	case orderAsc:
		direction = orderAsc
	default:
		return "", entities.ErrInvalidOrder
	}

	return " ORDER BY " + column + " " + direction, nil
}

func normalizeFrom(from time.Time) time.Time {
	if from.IsZero() {
		return time.Unix(0, 0).UTC()
	}
	return from
}

func normalizeTo(to time.Time) time.Time {
	if to.IsZero() {
		return time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC)
	}
	return to
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	return limit
}
