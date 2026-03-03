package staff

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/staff")
	g.GET("/roles", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"roles": []string{"owner", "manager", "cashier", "baker"}})
	})
}
