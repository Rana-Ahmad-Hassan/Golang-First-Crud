package initializers


import (
	"gorm.io/gorm"
	"gorm.io/driver/postgres"
	"log"
	"os"
)

var DB *gorm.DB

func ConnectDb() {
	var err error
	dsn := os.Getenv("DB_STRING")
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}
	log.Println("Database connection established", DB)
}