package database

import (
	"log"

	"github.com/brennoluan/api-students-gin/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConnectWithDatabase() {
	dsn := "host=localhost port=5432 user=root password=root dbname=root sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Panic(err)
	}

	DB = db

	DB.AutoMigrate(&models.Student{})
}
