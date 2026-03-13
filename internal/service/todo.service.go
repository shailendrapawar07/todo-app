package service

import (
	"context"
	"database/sql"
	"todo-app/internal/adapters"
	"todo-app/internal/dao"
)

type TodoService interface {
	Create(ctx context.Context, task string) (adapters.Todo, error)
	Search(ctx context.Context) ([]adapters.Todo, error)
	Get(ctx context.Context, id string) (adapters.Todo, error)
	Update(ctx context.Context, id, task string) (adapters.Todo, error)
}

type todoServiceImpl struct {
	todoDao dao.TodoDAO
}

func NewTodoService(db *sql.DB) TodoService {
	return &todoServiceImpl{
		todoDao: dao.NewTodoDAO(db),
	}
}

func (s *todoServiceImpl) Create(ctx context.Context, task string) (adapters.Todo, error) {
	result, err := s.todoDao.Create(ctx, task)
	return result, err
}

func (s *todoServiceImpl) Search(ctx context.Context) ([]adapters.Todo, error) {
	result, err := s.todoDao.Search(ctx)
	return result, err
}

func (s *todoServiceImpl) Get(ctx context.Context, id string) (adapters.Todo, error) {
	result, err := s.todoDao.Get(ctx, id)
	return result, err
}

func (s *todoServiceImpl) Update(ctx context.Context, id, task string) (adapters.Todo, error) {
	result, err := s.todoDao.Update(ctx, id, task)
	return result, err
}
