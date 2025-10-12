package todo

import (
	todomodel "preizin/internal/adapter/persistence/model/todo"
	domaintodo "preizin/internal/domain/todo"
)

func TodoToModel(r *domaintodo.TodoEntity) *todomodel.TodoModel {
	return &todomodel.TodoModel{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Status:      r.Status,
	}
}

func TodoToDomain(r *todomodel.TodoModel) *domaintodo.TodoEntity {
	return &domaintodo.TodoEntity{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Status:      r.Status,
	}
}
