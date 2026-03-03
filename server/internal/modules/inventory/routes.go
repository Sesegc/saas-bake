package inventory

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/inventory")
	g.GET("/alerts", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 库存/临期预警"})
	})
}
