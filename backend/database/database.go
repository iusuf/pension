package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	db *gorm.DB
	DB *gorm.DB
)

func Connect(dsn string) error {
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	db.Exec("CREATE SCHEMA IF NOT EXISTS pension")
	db.Exec("SET search_path TO pension, public")

	DB = db
	log.Println("Pension database connected (schema: pension)")
	return nil
}

func GetDB() *gorm.DB {
	return db
}

func GetDSN() string {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://tniuser:tnipassword@localhost:5435/tnidb?sslmode=disable&search_path=pension,public"
	}
	return dsn
}
