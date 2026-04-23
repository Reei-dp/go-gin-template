package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-gin-template/internal/database"
)

// DBOptions configures optional behavior for the DB middleware.
type DBOptions struct {
	// Skip, if set, can bypass opening a transaction (e.g. for CORS preflight).
	Skip func(c *gin.Context) bool
}

// DBSessionWithOptions creates a transaction per request and commits on success, unless Skip returns true.
func DBSessionWithOptions(pool *pgxpool.Pool, opts DBOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
		if opts.Skip != nil && opts.Skip(c) {
			c.Next()
			return
		}
		ctx := c.Request.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			log.Printf("db: begin: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database unavailable"})
			return
		}
		database.SetTx(c, tx)
		committed := false
		defer func() {
			if !committed {
				if rb := tx.Rollback(ctx); rb != nil {
					log.Printf("db: rollback: %v", rb)
				}
			}
		}()
		c.Next()
		if err := tx.Commit(ctx); err != nil {
			log.Printf("db: commit: %v", err)
			return
		}
		committed = true
	}
}
