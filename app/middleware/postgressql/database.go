package postgressql

import (
	"GoAPI-1/app/config"
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const DBContextKey = "db"

func PostgreSQL(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(DBContextKey, db)
		c.Next()
	}
}

func GetDB(c *gin.Context) (*sql.DB, bool) {
	value, exists := c.Get(DBContextKey)
	if !exists {
		return nil, false
	}

	db, ok := value.(*sql.DB)
	return db, ok
}

func InitPostgreSQL(cfg config.DatabaseConfig) (*sql.DB, error) {
	db, err := ConnectPostgreSQL(cfg)
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	return db, nil
}

func ClosePostgreSQL(db *sql.DB) error {
	if db == nil {
		return nil
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("database close failed: %w", err)
	}

	return nil
}

func InitGORM(dbConn *sql.DB) (*gorm.DB, error) {
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: dbConn,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("initialize gorm: %w", err)
	}

	return gormDB, nil
}
