package role

import (
	rolemapper "preizin/internal/adapter/persistence/mapper/role"
	roledomain "preizin/internal/domain/role"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) FindByID(id uuid.UUID) (*roledomain.RoleEntity, error) {
	var model roledomain.RoleEntity
	if err := r.db.First(&model, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

func (r *RoleRepository) Save(role *roledomain.RoleEntity) error {
	model := rolemapper.RoleToModel(role)
	return r.db.Save(model).Error
}
