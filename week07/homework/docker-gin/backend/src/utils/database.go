package utils

import (
	"fmt"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"english-learning/src/model"
)

var DB *gorm.DB

// InitDB initializes the database connection using environment variables.
// IMPORTANT: AutoMigrate is NOT used here. Database initialization is handled
// entirely by the Docker-mounted init.sql script.
func InitDB() error {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if host == "" {
		host = "db"
	}
	if port == "" {
		port = "3306"
	}
	if user == "" {
		user = "user"
	}
	if password == "" {
		password = "userpassword"
	}
	if dbName == "" {
		dbName = "english_learning_db"
	}

	// Try MySQL first
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbName)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err == nil {
		return nil
	}

	// Fallback to SQLite for development/demo
	fmt.Printf("MySQL connection failed (%v), falling back to SQLite...\n", err)
	DB, err = gorm.Open(sqlite.Open("english_learning.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to SQLite: %w", err)
	}

	// Auto-create tables for SQLite fallback (dev only)
	if err := DB.AutoMigrate(&model.User{}, &model.Word{}); err != nil {
		return fmt.Errorf("failed to auto-migrate SQLite: %w", err)
	}

	return nil
}

// GetDB returns the database connection instance.
func GetDB() *gorm.DB {
	return DB
}
