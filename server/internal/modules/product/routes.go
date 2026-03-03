package product

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Cost     float64 `json:"cost"`
}

var (
	products = []Product{{ID: 1, Name: "法棍", Category: "面包", Price: 12, Cost: 4.5}, {ID: 2, Name: "提拉米苏", Category: "蛋糕", Price: 28, Cost: 10}}
	pmu      sync.Mutex
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/products")
	g.GET("", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"items": products}) })
	g.POST("", func(c *gin.Context) {
		var p Product
		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		pmu.Lock()
		defer pmu.Unlock()
		p.ID = len(products) + 1
		products = append(products, p)
		c.JSON(http.StatusCreated, p)
	})
}
