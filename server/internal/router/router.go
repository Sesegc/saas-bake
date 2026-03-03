package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"saas-bake/server/internal/config"
	bimodule "saas-bake/server/internal/modules/bi"
	"saas-bake/server/internal/modules/cashier"
	"saas-bake/server/internal/modules/finance"
	"saas-bake/server/internal/modules/inventory"
	"saas-bake/server/internal/modules/member"
	"saas-bake/server/internal/modules/product"
	"saas-bake/server/internal/modules/staff"
	storemodule "saas-bake/server/internal/modules/store"
)

func New(cfg config.Config) *gin.Engine {
	r := gin.Default()
	if cfg.AllowCors {
		r.Use(corsMiddleware())
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": cfg.AppName})
	})

	api := r.Group("/api/v1")
	cashier.RegisterRoutes(api)
	finance.RegisterRoutes(api)
	product.RegisterRoutes(api)
	storemodule.RegisterRoutes(api)
	staff.RegisterRoutes(api)
	inventory.RegisterRoutes(api)
	member.RegisterRoutes(api)
	bimodule.RegisterRoutes(api)
	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
