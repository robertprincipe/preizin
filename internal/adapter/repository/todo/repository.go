package todo

import (
	todomapper "preizin/internal/adapter/persistence/mapper/todo"
	todomodel "preizin/internal/adapter/persistence/model/todo"
	// "preizin/internal/domain/todo"
	tododomain "preizin/internal/domain/todo"

	"gorm.io/gorm"
)

type TodoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Find() (*[]tododomain.TodoEntity, error) {
	var todos []todomodel.TodoModel
	if err := r.db.Find(&todos).Error; err != nil {
		return nil, err
	}

	var entities []tododomain.TodoEntity
	for _, m := range todos {
		entities = append(entities, *todomapper.TodoToDomain(&m))
	}

	return &entities, nil
}
