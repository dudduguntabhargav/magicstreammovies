package main

import (
	"fmt"
	"github.com/bhargavduddugunta/MagicStreamMovies/Server/MagicStreamMoviesServer/database"
	"github.com/bhargavduddugunta/MagicStreamMovies/Server/MagicStreamMoviesServer/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to MongoDB
	client := database.Connect()

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Bhargav!")
	})

	routes.SetupUnProtectedRoutes(router, client)
	routes.SetupProtectedRoutes(router, client)

	err := router.Run(":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

