// Package app builds the Gin engine (CORS, middleware, route registration) like `configuration.app.App` in the FastAPI template.
package app

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-gin-template/internal/config"
	"go-gin-template/internal/middleware"
	"go-gin-template/internal/routers"
)

// New returns a fully configured *gin.Engine.
func New(cfg *config.Config, pool *pgxpool.Pool) *gin.Engine {
	gin.SetMode(cfg.HTTP.Mode)
	r := gin.New()
	r.Use(middleware.RequestID(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.DBSessionWithOptions(pool, middleware.DBOptions{Skip: skipDBOnOptions}))

	api := r.Group("/api")
	routers.MountAPI(api, cfg)
	return r
}

func skipDBOnOptions(c *gin.Context) bool {
	return c.Request.Method == http.MethodOptions
}
