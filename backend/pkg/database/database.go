package database

import (
	"fmt"
	"log"

	"hotel-management-system/backend/internal/model"
	"hotel-management-system/backend/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func NewDatabase(cfg *config.Config, useSQLite bool) (*Database, error) {
	var db *gorm.DB
	var err error

	if useSQLite {
		dsn := cfg.Database.GetSQLiteDSN()
		db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
		}
		log.Println("Connected to SQLite database")
	} else {
		dsn := cfg.Database.GetMySQLDSN()
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
		}
		log.Println("Connected to MySQL database")
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.Property{},
		&model.RoomType{},
		&model.Room{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &Database{DB: db}, nil
}

func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}