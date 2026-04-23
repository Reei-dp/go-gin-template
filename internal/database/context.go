package database

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const ctxTxKey = "db_tx"

// SetTx stores the per-request transaction on the Gin context.
func SetTx(c *gin.Context, tx pgx.Tx) {
	c.Set(ctxTxKey, tx)
}

// GetTx returns the per-request transaction, or an error if missing.
func GetTx(c *gin.Context) (pgx.Tx, bool) {
	v, ok := c.Get(ctxTxKey)
	if !ok {
		return nil, false
	}
	tx, ok := v.(pgx.Tx)
	return tx, ok
}
