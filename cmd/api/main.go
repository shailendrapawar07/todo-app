package main

import (
	"log"
	"todo-app/config"
	"todo-app/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	//connect db
	config.Load()
	db := config.ConnectDB()
	defer db.Close()

	//routes initialization
	r := gin.Default()
	routes.LoadTodoRoutes(r, db)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Pong",
		})
	})

	log.Println("🚀 Server running on port " + config.AppConfig.AppPort)

	if err := r.Run(":" + config.AppConfig.AppPort); err != nil {
		log.Fatal(err)
	}
}
