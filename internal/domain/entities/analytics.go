package entities

import "time"

type Summary struct {
	Sum    float64
	Avg    float64
	Count  int64
	Median float64
	P90    float64
}

type Bucket struct {
	Label  string
	Sum    float64
	Avg    float64
	Count  int64
	Median float64
	P90    float64
}

type Filter struct {
	From     time.Time
	To       time.Time
	Type     string
	Category string
}

type ListFilter struct {
	Filter
	Sort  string
	Order string
	Limit int
}

type GroupBy string

const (
	GroupByDay      GroupBy = "day"
	GroupByWeek     GroupBy = "week"
	GroupByMonth    GroupBy = "month"
	GroupByCategory GroupBy = "category"
)

func ParseGroupBy(value string) (GroupBy, error) {
	switch GroupBy(value) {
	case GroupByDay, GroupByWeek, GroupByMonth, GroupByCategory:
		return GroupBy(value), nil
	default:
		return "", ErrInvalidGroupBy
	}
}
