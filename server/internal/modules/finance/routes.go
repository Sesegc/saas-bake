package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/finance")
	g.GET("/daily-summary", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"totalIncome":  5800.5,
			"refundAmount": 120,
			"netIncome":    5680.5,
			"orderCount":   162,
		})
	})
	g.GET("/reconcile", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"platform": "meituan", "status": "pending", "amount": 1200}, {"platform": "eleme", "status": "done", "amount": 980}}})
	})
}
