// Package postgresql opens the PostgreSQL connection. The folders below it have the
// migrations, the models and the queries.
package postgresql

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open prepares a connection pool without connecting yet. The API can then
// start while PostgreSQL is down and report that through its health check.
func Open(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		DisableAutomaticPing: true,
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold: 200 * time.Millisecond,
			LogLevel:      logger.Warn,
			// Shows $1 instead of the value, because values are message texts and
			// personal information.
			ParameterizedQueries: true,
		}),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}
