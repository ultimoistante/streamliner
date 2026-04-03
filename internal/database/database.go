package database

import (
	"streamliner/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	db.Exec("PRAGMA foreign_keys=ON;")

	if err := db.AutoMigrate(
		&models.User{},
		&models.Source{},
		&models.Stream{},
		&models.Channel{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
