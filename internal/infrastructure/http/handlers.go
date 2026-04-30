package handler

import (
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"SalesTracker/internal/domain/entities"
	"SalesTracker/internal/domain/service"
	"SalesTracker/internal/infrastructure/http/generated"
)

type Handler struct {
	items     service.Item
	analytics service.Analytics
	listLimit int
}

func NewHandler(items service.Item, analytics service.Analytics, listLimit int) *Handler {
	return &Handler{
		items:     items,
		analytics: analytics,
		listLimit: listLimit,
	}
}

func (h *Handler) ListItems(c *gin.Context, params generated.ListItemsParams) {
	filter := entities.ListFilter{
		Filter: buildFilter(params.From, params.To, params.Type, params.Category),
		Sort:   enumString(params.Sort),
		Order:  enumString(params.Order),
		Limit:  h.listLimit,
	}

	items, err := h.items.List(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	resp := make([]generated.ItemResponse, len(items))
	for i, item := range items {
		resp[i] = toItemResponse(item)
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) CreateItem(c *gin.Context) {
	var req generated.ItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
		return
	}

	item, err := h.items.Create(c.Request.Context(),
		entities.ItemType(req.Type), req.Amount, req.Category, req.OccurredAt, optionalString(req.Note))
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toItemResponse(item))
}

func (h *Handler) UpdateItem(c *gin.Context, id generated.ItemID) {
	var req generated.ItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
		return
	}

	item, err := h.items.Update(c.Request.Context(), id,
		entities.ItemType(req.Type), req.Amount, req.Category, req.OccurredAt, optionalString(req.Note))
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toItemResponse(item))
}

func (h *Handler) DeleteItem(c *gin.Context, id generated.ItemID) {
	if err := h.items.Delete(c.Request.Context(), id); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetAnalytics(c *gin.Context, params generated.GetAnalyticsParams) {
	filter := buildFilter(params.From, params.To, params.Type, params.Category)

	summary, err := h.analytics.Summary(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, generated.AnalyticsResponse{
		Sum:    summary.Sum,
		Avg:    summary.Avg,
		Count:  summary.Count,
		Median: summary.Median,
		P90:    summary.P90,
	})
}

func (h *Handler) GetGroupedAnalytics(c *gin.Context, params generated.GetGroupedAnalyticsParams) {
	groupBy, err := entities.ParseGroupBy(string(params.GroupBy))
	if err != nil {
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
		return
	}

	filter := buildFilter(params.From, params.To, params.Type, params.Category)

	buckets, err := h.analytics.Grouped(c.Request.Context(), filter, groupBy)
	if err != nil {
		h.writeError(c, err)
		return
	}

	resp := make([]generated.GroupedBucket, len(buckets))
	for i, bucket := range buckets {
		resp[i] = generated.GroupedBucket{
			Label:  bucket.Label,
			Sum:    bucket.Sum,
			Avg:    bucket.Avg,
			Count:  bucket.Count,
			Median: bucket.Median,
			P90:    bucket.P90,
		}
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ExportItems(c *gin.Context, params generated.ExportItemsParams) {
	filter := entities.ListFilter{
		Filter: buildFilter(params.From, params.To, params.Type, params.Category),
		Sort:   enumString(params.Sort),
		Order:  enumString(params.Order),
		Limit:  h.listLimit,
	}

	items, err := h.items.List(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", `attachment; filename="items.csv"`)

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"id", "type", "amount", "category", "occurred_at", "note", "created_at"})
	for _, item := range items {
		_ = writer.Write([]string{
			item.ID.String(),
			string(item.Type),
			strconv.FormatFloat(item.Amount, 'f', 2, 64),
			item.Category,
			item.OccurredAt.Format(time.RFC3339),
			item.Note,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, entities.ErrItemNotFound):
		c.JSON(http.StatusNotFound, generated.ErrorResponse{Error: err.Error()})
	case errors.Is(err, entities.ErrInvalidType),
		errors.Is(err, entities.ErrNegativeAmount),
		errors.Is(err, entities.ErrEmptyCategory),
		errors.Is(err, entities.ErrInvalidDate),
		errors.Is(err, entities.ErrInvalidGroupBy),
		errors.Is(err, entities.ErrInvalidSort),
		errors.Is(err, entities.ErrInvalidOrder):
		c.JSON(http.StatusBadRequest, generated.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, generated.ErrorResponse{Error: "internal server error"})
	}
}

func buildFilter(from, to *time.Time, itemType, category *string) entities.Filter {
	filter := entities.Filter{
		Type:     optionalString(itemType),
		Category: optionalString(category),
	}
	if from != nil {
		filter.From = *from
	}
	if to != nil {
		filter.To = *to
	}
	return filter
}

func toItemResponse(item *entities.Item) generated.ItemResponse {
	return generated.ItemResponse{
		Id:         item.ID,
		Type:       generated.ItemType(item.Type),
		Amount:     item.Amount,
		Category:   item.Category,
		OccurredAt: item.OccurredAt,
		Note:       item.Note,
		CreatedAt:  item.CreatedAt,
	}
}

func enumString[T ~string](value *T) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
