package member

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/members")
	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"id": 1, "name": "张三", "phone": "13800000000", "balance": 230}, {"id": 2, "name": "李四", "phone": "13900000000", "balance": 0}}})
	})
	g.GET("/recall-list", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"name": "王五", "phone": "13700000000", "daysNoConsume": 9}}})
	})
}
