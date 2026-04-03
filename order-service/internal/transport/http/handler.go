package http

import (
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"order-service/internal/usecase"
)

type Handler struct {
	orderUC usecase.OrderUseCase
}

func NewHandler(orderUC usecase.OrderUseCase) *Handler {
	return &Handler{orderUC: orderUC}
}

type createOrderRequest struct {
	CustomerID string `json:"customer_id"`
	ItemName   string `json:"item_name"`
	Amount     int64  `json:"amount"`
}

type orderResponse struct {
	ID         string `json:"id"`
	CustomerID string `json:"customer_id"`
	ItemName   string `json:"item_name"`
	Amount     int64  `json:"amount"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

func (h *Handler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	idempotencyKey := c.GetHeader("Idempotency-Key")

	order, err := h.orderUC.CreateOrder(c.Request.Context(), usecase.CreateOrderInput{
		CustomerID:     req.CustomerID,
		ItemName:       req.ItemName,
		Amount:         req.Amount,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		if errors.Is(err, usecase.ErrPaymentUnavailable) {
			c.JSON(nethttp.StatusServiceUnavailable, gin.H{
				"error": "payment service unavailable",
				"order": orderResponse{
					ID:         order.ID,
					CustomerID: order.CustomerID,
					ItemName:   order.ItemName,
					Amount:     order.Amount,
					Status:     order.Status,
					CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				},
			})
			return
		}
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	statusCode := nethttp.StatusCreated
	if idempotencyKey != "" {
		statusCode = nethttp.StatusOK
	}

	c.JSON(statusCode, orderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		ItemName:   order.ItemName,
		Amount:     order.Amount,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *Handler) GetOrderByID(c *gin.Context) {
	order, err := h.orderUC.GetOrderByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	c.JSON(nethttp.StatusOK, orderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		ItemName:   order.ItemName,
		Amount:     order.Amount,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *Handler) CancelOrder(c *gin.Context) {
	order, err := h.orderUC.CancelOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		if err.Error() == "only pending orders can be cancelled" {
			c.JSON(nethttp.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(nethttp.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	c.JSON(nethttp.StatusOK, orderResponse{
		ID:         order.ID,
		CustomerID: order.CustomerID,
		ItemName:   order.ItemName,
		Amount:     order.Amount,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *Handler) GetRecentOrders(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}

	orders, err := h.orderUC.GetRecentOrders(c.Request.Context(), limit)
	if err != nil {
		c.JSON(nethttp.StatusInternalServerError, gin.H{"error": "failed to fetch orders"})
		return
	}

	result := make([]orderResponse, 0, len(orders))
	for _, order := range orders {
		result = append(result, orderResponse{
			ID:         order.ID,
			CustomerID: order.CustomerID,
			ItemName:   order.ItemName,
			Amount:     order.Amount,
			Status:     order.Status,
			CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(nethttp.StatusOK, result)
}
