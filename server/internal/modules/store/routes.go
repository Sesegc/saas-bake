package store

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/stores")
	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"id": 1, "name": "总店", "city": "杭州"}, {"id": 2, "name": "西湖店", "city": "杭州"}}})
	})
}
