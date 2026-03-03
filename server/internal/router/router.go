package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"saas-bake/server/internal/auth"
	"saas-bake/server/internal/config"
	"saas-bake/server/internal/middleware"
	authmodule "saas-bake/server/internal/modules/auth"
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
	authSvc := auth.NewService()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": cfg.AppName})
	})

	registerAPI(r.Group("/api/v1"), authSvc)
	registerAPI(r.Group("/api"), authSvc)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "route not found",
			"hint":    "use /api/v1 or /api prefix",
			"path":    c.Request.URL.Path,
			"example": []string{"/api/v1/auth/login", "/api/auth/login"},
		})
	})
	return r
}

func registerAPI(api *gin.RouterGroup, authSvc *auth.Service) {
	authmodule.RegisterRoutes(api, authSvc)

	secure := api.Group("")
	secure.Use(middleware.RequireAuth(authSvc))
	cashier.RegisterRoutes(secure)
	finance.RegisterRoutes(secure)
	product.RegisterRoutes(secure)
	storemodule.RegisterRoutes(secure)
	staff.RegisterRoutes(secure)
	inventory.RegisterRoutes(secure)
	member.RegisterRoutes(secure)
	bimodule.RegisterRoutes(secure)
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
