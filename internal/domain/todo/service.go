package todo

type Service interface {
	Find() (*[]TodoEntity, error)
}
