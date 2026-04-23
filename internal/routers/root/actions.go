package root

import (
	"context"

	"github.com/gin-gonic/gin"
	"go-gin-template/internal/redisclient"
)

// HealthCheck performs DB + Redis checks (same flow as _health in the FastAPI template).
func HealthCheck(c *gin.Context) *HealthCheckResponse {
	ctx := c.Request.Context()
	dal := NewDAL(c)

	status := HealthStatusHealthy
	dbStatus := "unknown"
	redisStatus := "unknown"

	if dal.Tx == nil {
		return &HealthCheckResponse{Status: HealthStatusUnhealthy, Database: "error: no session", Redis: redisStatus}
	}
	var one int
	if err := dal.Tx.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		status = HealthStatusUnhealthy
		dbStatus = "error: " + err.Error()
	} else {
		dbStatus = "connected"
	}

	redisStatus = checkRedis(ctx, &status)

	return &HealthCheckResponse{
		Status:   status,
		Database: dbStatus,
		Redis:    redisStatus,
	}
}

const healthTmpKey = "_health_check"

func checkRedis(ctx context.Context, status *HealthStatus) string {
	if redisclient.Client == nil {
		*status = HealthStatusUnhealthy
		return "error: redis not configured"
	}
	if err := redisclient.Set(ctx, healthTmpKey, "ok", 10); err != nil {
		*status = HealthStatusUnhealthy
		return "error: " + err.Error()
	}
	v, err := redisclient.Get(ctx, healthTmpKey)
	if err != nil || v != "ok" {
		*status = HealthStatusUnhealthy
		if err != nil {
			return "error: " + err.Error()
		}
		return "connection_failed"
	}
	_ = redisclient.Delete(ctx, healthTmpKey)
	return "connected"
}
