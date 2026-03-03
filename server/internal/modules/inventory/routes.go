package inventory

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/inventory")
	g.GET("/alerts", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"material": "面粉", "stock": 20, "threshold": 30, "type": "low"}, {"material": "淡奶油", "stock": 8, "threshold": 10, "type": "expiring"}}})
	})
}
