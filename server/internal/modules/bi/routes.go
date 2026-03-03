package bi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/bi")
	g.GET("/dashboard", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"todayIncome":     5680.5,
			"yesterdayIncome": 5220,
			"topProducts":     []gin.H{{"name": "法棍", "count": 38}, {"name": "可颂", "count": 32}},
			"incomeRank":      []gin.H{{"store": "总店", "income": 3200}, {"store": "西湖店", "income": 2480}},
		})
	})
}
