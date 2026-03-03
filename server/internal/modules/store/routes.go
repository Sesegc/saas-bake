package store

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Store struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

var (
	stores = []Store{{ID: 1, Name: "总店", City: "杭州"}, {ID: 2, Name: "西湖店", City: "杭州"}}
	smu    sync.Mutex
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/stores")
	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": stores})
	})
	g.POST("", func(c *gin.Context) {
		var s Store
		if err := c.ShouldBindJSON(&s); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		smu.Lock()
		defer smu.Unlock()
		s.ID = len(stores) + 1
		stores = append(stores, s)
		c.JSON(http.StatusCreated, s)
	})
}
