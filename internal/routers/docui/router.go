// Package docui registers Swagger UI (HTTP Basic) and public OpenAPI JSON, matching /api/docs and /api/openapi.json in the FastAPI template.
package docui

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swagFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag"
	_ "go-gin-template/docs" // register SwaggerInfo for swag.ReadDoc
	"go-gin-template/internal/config"
)

// Register mounts OpenAPI (public) and Swagger UI (protected) under the /api group.
func Register(g *gin.RouterGroup, cfg *config.Config) {
	g.GET("/openapi.json", func(c *gin.Context) {
		doc, err := swag.ReadDoc()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "openapi unavailable"})
			return
		}
		c.Data(http.StatusOK, "application/json", []byte(doc))
	})

	protected := g.Group("/")
	protected.Use(RequireHTTPBasic(&cfg.Docs))
	protected.GET("/docs/*any", ginSwagger.WrapHandler(
		swagFiles.Handler,
		ginSwagger.URL("/api/openapi.json"),
	))
}

// RequireHTTPBasic enforces the same [DOCS] username/password as the FastAPI template.
func RequireHTTPBasic(d *config.Docs) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, p, ok := c.Request.BasicAuth()
		if !ok || u != d.Username || p != d.Password {
			c.Header("WWW-Authenticate", `Basic realm="docs"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Incorrect email or password"})
			return
		}
		c.Next()
	}
}
