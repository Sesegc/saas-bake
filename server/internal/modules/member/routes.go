package member

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/members")
	g.GET("/recall-list", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "TODO: 7天未消费会员召回清单"})
	})
}
