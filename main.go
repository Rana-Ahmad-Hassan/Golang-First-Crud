package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
    "github.com/Rana-Ahmad-Hassan/go-api/initializers"
	"github.com/Rana-Ahmad-Hassan/go-api/controllers"
)

func init() {
	initializers.LoadEnv()
	initializers.ConnectDb()
}

func main() {
	router := gin.Default()

	// Simple GET endpoint
	router.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	router.POST("/create/posts", controllers.CreatePost)
	router.GET("/posts", controllers.GetPosts)
	router.DELETE("/posts/:id", controllers.DeletePostById)
	router.PUT("/posts/:id", controllers.UpdatePostById)

	router.Run()
}
