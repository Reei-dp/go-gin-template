// Package root implements the root API group (e.g. health) with DTOs and handlers.
package root

// HealthStatus is the overall service health.
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// HealthCheckResponse matches the Pydantic HealthCheckResponse in the FastAPI template.
type HealthCheckResponse struct {
	Status   HealthStatus `json:"status"`
	Database string       `json:"database"`
	Redis    string       `json:"redis"`
}
