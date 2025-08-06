package main

import (
	"github.com/Rana-Ahmad-Hassan/go-api/models"
	"github.com/Rana-Ahmad-Hassan/go-api/initializers"
)

func init() {
	initializers.LoadEnv()
	initializers.ConnectDb()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
