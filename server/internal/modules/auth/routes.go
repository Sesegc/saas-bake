package authmodule

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"saas-bake/server/internal/auth"
)

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func RegisterRoutes(api *gin.RouterGroup, svc *auth.Service) {
	g := api.Group("/auth")
	g.POST("/login", func(c *gin.Context) {
		var req loginReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		token, user, ok := svc.Login(req.Username, req.Password)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
	})
}
