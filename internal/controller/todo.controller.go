package controller

import (
	"database/sql"
	"todo-app/internal/adapters"
	"todo-app/internal/service"
	"todo-app/internal/utils"

	"github.com/gin-gonic/gin"
)

type TodoController interface {
	Create(ctx *gin.Context)
	Search(ctx *gin.Context)
	Get(ctx *gin.Context)
	Update(ctx *gin.Context)
}

type todoControllerImpl struct {
	todoService service.TodoService
}

func NewTodoController(db *sql.DB) TodoController {
	return &todoControllerImpl{
		todoService: service.NewTodoService(db),
	}
}

func (c *todoControllerImpl) Create(ginContext *gin.Context) {

	// _ := ginContext.Request.Context()
	var req adapters.CreateTodoRequest

	err := ginContext.ShouldBindJSON(&req)

	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Invalid payload", err.Error())
		return
	}

	result, err := c.todoService.Create(ginContext, req.Task)

	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Error creating todo", err.Error())
		return
	}

	utils.SuccessReponse(ginContext, 201, "Todo created", result)
}

func (c *todoControllerImpl) Search(ginContext *gin.Context) {

	result, err := c.todoService.Search(ginContext)
	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Error while retriving toodes", err)
		return
	}

	utils.SuccessReponse(ginContext, 200, "Todo Recieved", result)
}

func (c *todoControllerImpl) Get(ginContext *gin.Context) {

	id := ginContext.Param("id")
	if id == "" {
		utils.ErrorResponse(ginContext, 400, "Invalid id", nil)
		return
	}
	result, err := c.todoService.Get(ginContext, id)
	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Error while retriving toodes", err)
		return
	}
	utils.SuccessReponse(ginContext, 200, "Todo Recieved", result)
}

func (c *todoControllerImpl) Update(ginContext *gin.Context) {

	id := ginContext.Param("id")
	if id == "" {
		utils.ErrorResponse(ginContext, 400, "Invalid id", nil)
		return
	}
	//bind json
	var req adapters.UpdateTodoRequest
	err := ginContext.ShouldBindJSON(&req)
	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Invalid payload", nil)
		return
	}

	//hit service
	result, err := c.todoService.Update(ginContext, id, req.Task)
	if err != nil {
		utils.ErrorResponse(ginContext, 400, "Internal server error", nil)
		return
	}
	utils.SuccessReponse(ginContext, 200, "Todo updates", result)
}
