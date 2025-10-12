package todo

import (
	"time"

	"github.com/google/uuid"
)

type TodoEntity struct {
	ID          uuid.UUID
	Name        string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
