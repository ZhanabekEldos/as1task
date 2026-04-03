package app

import (
	"github.com/gin-gonic/gin"

	httptransport "payment-service/internal/transport/http"
)

func NewRouter(handler *httptransport.Handler) *gin.Engine {
	r := gin.Default()
	r.POST("/payments", handler.CreatePayment)
	r.GET("/payments/:order_id", handler.GetPaymentByOrderID)
	return r
}
