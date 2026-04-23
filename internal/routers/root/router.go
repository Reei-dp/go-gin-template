package root

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Register adds routes under the given group (e.g. prefix /api/root from the app).
func Register(g *gin.RouterGroup) {
	g.GET("/health", health)
}

// health godoc
// @Summary      Health check
// @Description  Check database and Redis (same as the FastAPI template).
// @Tags         root
// @Produce      json
// @Success      200  {object}  HealthCheckResponse
// @Failure      503  {object}  map[string]string
// @Router       /root/health [get]
func health(c *gin.Context) {
	res := HealthCheck(c)
	if res.Status == HealthStatusUnhealthy {
		c.JSON(http.StatusServiceUnavailable, res)
		return
	}
	c.JSON(http.StatusOK, res)
}
