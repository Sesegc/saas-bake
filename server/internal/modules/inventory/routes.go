package inventory

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Material struct {
	Material  string `json:"material"`
	Stock     int    `json:"stock"`
	Threshold int    `json:"threshold"`
	Type      string `json:"type"`
}

var (
	alerts = []Material{{Material: "面粉", Stock: 20, Threshold: 30, Type: "low"}, {Material: "淡奶油", Stock: 8, Threshold: 10, Type: "expiring"}}
	amu    sync.Mutex
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/inventory")
	g.GET("/alerts", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": alerts})
	})
	g.POST("/adjust", func(c *gin.Context) {
		var req struct {
			Material string `json:"material" binding:"required"`
			Delta    int    `json:"delta" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		amu.Lock()
		defer amu.Unlock()
		for i := range alerts {
			if alerts[i].Material == req.Material {
				alerts[i].Stock += req.Delta
				if alerts[i].Stock < alerts[i].Threshold {
					alerts[i].Type = "low"
				} else {
					alerts[i].Type = "normal"
				}
				c.JSON(http.StatusOK, alerts[i])
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "material not found"})
	})
}
