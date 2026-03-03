package cashier

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	mem "saas-bake/server/internal/store"
)

var memoryStore = mem.NewMemory()

type createOrderReq struct {
	StoreID   uint    `json:"storeId" binding:"required"`
	Scene     string  `json:"scene" binding:"required"`
	PayMethod string  `json:"payMethod" binding:"required"`
	OriginAmt float64 `json:"originAmt" binding:"required"`
	Discount  float64 `json:"discount"`
}

type refundReq struct {
	Reason string `json:"reason" binding:"required"`
}

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/cashier")
	g.POST("/orders", createOrder)
	g.GET("/orders", listOrders)
	g.POST("/orders/:orderNo/refund", refundOrder)
}

func createOrder(c *gin.Context) {
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order := mem.Order{
		OrderNo:   "ORD" + time.Now().Format("20060102150405"),
		StoreID:   req.StoreID,
		Scene:     req.Scene,
		PayMethod: req.PayMethod,
		OriginAmt: req.OriginAmt,
		Discount:  req.Discount,
		PaidAmt:   req.OriginAmt - req.Discount,
	}
	memoryStore.CreateOrder(order)
	c.JSON(http.StatusCreated, order)
}

func listOrders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": memoryStore.ListOrders()})
}

func refundOrder(c *gin.Context) {
	var req refundReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, ok := memoryStore.RefundOrder(c.Param("orderNo"), req.Reason)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	c.JSON(http.StatusOK, updated)
}
