package store

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/stores")
	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 门店管理与数据权限"})
	})
}
