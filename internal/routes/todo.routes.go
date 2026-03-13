package routes

import (
	"database/sql"
	"todo-app/internal/controller"

	"github.com/gin-gonic/gin"
)

func LoadTodoRoutes(router *gin.Engine, db *sql.DB) {

	//pass db pool
	TodoController := controller.NewTodoController(db)

	//group todo routes
	todoRouter := router.Group("/todos")

	todoRouter.GET("/:id", TodoController.Get)
	todoRouter.GET("/", TodoController.Search)
	todoRouter.POST("/", TodoController.Create)
	todoRouter.PUT("/:id", TodoController.Update)

}
