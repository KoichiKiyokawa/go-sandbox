package db

import (
	"gqlgen-gorm-gen/infra/db/dbmodel"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&dbmodel.User{}, &dbmodel.Post{}); err != nil {
		return nil, err
	}

	return db, nil
}
