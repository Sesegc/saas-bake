package product

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/products")
	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 商品列表/分页"})
	})
}
