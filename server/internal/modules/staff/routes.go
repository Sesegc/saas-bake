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
	g.GET("/commissions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"name": "收银A", "amount": 780, "orders": 220}, {"name": "收银B", "amount": 610, "orders": 186}}})
	})
}
