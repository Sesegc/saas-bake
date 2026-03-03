package member

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type Member struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Phone   string  `json:"phone"`
	Balance float64 `json:"balance"`
}

var (
	members = []Member{{ID: 1, Name: "张三", Phone: "13800000000", Balance: 230}, {ID: 2, Name: "李四", Phone: "13900000000", Balance: 0}}
	mmu     sync.Mutex
)

func RegisterRoutes(api *gin.RouterGroup) {
	g := api.Group("/members")
	g.GET("", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"items": members}) })
	g.POST("", func(c *gin.Context) {
		var m Member
		if err := c.ShouldBindJSON(&m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		mmu.Lock()
		defer mmu.Unlock()
		m.ID = len(members) + 1
		members = append(members, m)
		c.JSON(http.StatusCreated, m)
	})
	g.GET("/recall-list", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{{"name": "王五", "phone": "13700000000", "daysNoConsume": 9}}})
	})
}
