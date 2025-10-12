package todo

import (
	tododomain "preizin/internal/domain/todo"
)

type service struct {
	repo tododomain.Repository
}

func NewService(repo tododomain.Repository) tododomain.Service {
	return &service{repo: repo}
}

func (r *service) Find() (*[]tododomain.TodoEntity, error) {
	return r.repo.Find()
}
