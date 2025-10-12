package todo

type Repository interface {
	Find() (*[]TodoEntity, error)
}
