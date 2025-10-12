package user

import "github.com/google/uuid"

type Repository interface {
	Save(*UserEntity) error
	FindByID(id uuid.UUID) (*UserEntity, error)
	FindByUsername(username string) (*UserEntity, error)
	ExistsUsername(username string) (bool, error)
	ExistsEmail(email string) (bool, error)
	GetPermissionsByUserID(id uuid.UUID) ([]string, error)
}
