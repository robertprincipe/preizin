package user

import (
	"time"

	"github.com/google/uuid"
)

type UserEntity struct {
	ID        uuid.UUID
	Username  string
	Email     string
	Password  string
	Status    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
