package root

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"go-gin-template/internal/database"
)

// DAL is the data access layer for the root module (per-request session like FastAPI RootDAL).
type DAL struct {
	Tx pgx.Tx
}

// NewDAL returns a DAL using the per-request transaction from middleware.
func NewDAL(c *gin.Context) *DAL {
	tx, ok := database.GetTx(c)
	if !ok {
		return &DAL{Tx: nil}
	}
	return &DAL{Tx: tx}
}
