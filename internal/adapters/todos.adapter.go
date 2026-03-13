package adapters

type Todo struct {
	Id     string
	Task   string
	Status string
	// priority int
}

type CreateTodoRequest struct {
	Task string `json:"task" binding:"required"`
	// Priority int    `json:"priority" binding:"required"`
}

type UpdateTodoRequest struct {
	Task string `json:"task" binding:"required"`
	// Priority int    `json:"priority" binding:"required"`
}
