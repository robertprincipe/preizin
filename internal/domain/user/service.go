package user

import "github.com/google/uuid"

type Service interface {
	Profile(id uuid.UUID) (*UserEntity, error)
}
