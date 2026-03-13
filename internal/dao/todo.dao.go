package dao

import (
	"context"
	"database/sql"
	"todo-app/internal/adapters"
	"todo-app/internal/db/models"

	"github.com/aarondl/opt/omit"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
)

type TodoDAO interface {
	Get(ctx context.Context, id string) (adapters.Todo, error)
	Create(ctx context.Context, task string) (adapters.Todo, error)
	Search(ctx context.Context) ([]adapters.Todo, error)

	Update(ctx context.Context, id, task string) (adapters.Todo, error)
}

type todoDaoImpl struct {
	db bob.DB
}

//export using function
func NewTodoDAO(db *sql.DB) TodoDAO {
	return &todoDaoImpl{
		db: bob.NewDB(db),
	}
}

func (d *todoDaoImpl) Get(ctx context.Context, id string) (adapters.Todo, error) {

	result, err := models.Todos.Query(
		sm.Where(models.Todos.Columns.ID.EQ(psql.Arg(id))),
	).One(ctx, d.db)
	if err != nil {
		return adapters.Todo{}, err
	}

	return d.toAdapter(result), nil
}
func (d *todoDaoImpl) Create(ctx context.Context, task string) (adapters.Todo, error) {

	setter := &models.TodoSetter{
		Task:   omit.From(task),
		Status: omit.From("todo"),
	}

	row, err := models.Todos.Insert(setter).One(ctx, d.db)

	if err != nil {
		return adapters.Todo{}, err
	}

	return d.toAdapter(row), nil

}
func (d *todoDaoImpl) Search(ctx context.Context) ([]adapters.Todo, error) {

	result, err := models.Todos.Query().All(ctx, d.db)
	if err != nil {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	list := []adapters.Todo{}

	for _, v := range result {
		v := d.toAdapter(v)
		list = append(list, v)
	}
	return list, nil

}
func (d *todoDaoImpl) Update(ctx context.Context, id, task string) (adapters.Todo, error) {
	//find record
	todo, err := models.Todos.Query(
		sm.Where(models.Todos.Columns.ID.EQ(psql.Arg(id))),
	).One(ctx, d.db)

	if err != nil {
		return adapters.Todo{}, err
	}

	setter := &models.TodoSetter{
		Task: omit.From(task),
	}

	err = todo.Update(ctx, d.db, setter)
	if err != nil {
		return adapters.Todo{}, err
	}

	return d.toAdapter(todo), nil
}

// mapper function
func (d *todoDaoImpl) toAdapter(row *models.Todo) adapters.Todo {

	result := adapters.Todo{
		// Id:     row.ID,
		Task:   row.Task,
		Status: row.Status,
	}
	return result
}
