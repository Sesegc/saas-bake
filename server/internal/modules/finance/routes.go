package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/finance")
	g.GET("/daily-summary", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 日结/月结统计（接入MySQL聚合）"})
	})
	g.GET("/reconcile", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 平台账单对账"})
	})
}
