// Package routers is the single place that wires API groups (see FastAPI `Router.routers`).
package routers

import (
	"github.com/gin-gonic/gin"
	"go-gin-template/internal/config"
	"go-gin-template/internal/routers/docui"
	"go-gin-template/internal/routers/root"
)

// MountAPI registers all routes under the /api prefix.
func MountAPI(api *gin.RouterGroup, cfg *config.Config) {
	docui.Register(api, cfg)
	root.Register(api.Group("/root"))
}
