package app

import (
	"github.com/gin-gonic/gin"

	httptransport "order-service/internal/transport/http"
)

func NewRouter(handler *httptransport.Handler) *gin.Engine {
	r := gin.Default()
	r.POST("/orders", handler.CreateOrder)
	r.GET("/orders/recent", handler.GetRecentOrders)
	r.GET("/orders/:id", handler.GetOrderByID)
	r.PATCH("/orders/:id/cancel", handler.CancelOrder)
	return r
}
