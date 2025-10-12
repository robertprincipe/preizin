package permission

import (
	permissionmapper "preizin/internal/adapter/persistence/mapper/permission"
	permissionmodel "preizin/internal/adapter/persistence/model/permission"
	// "preizin/internal/domain/permission"
	permissiondomain "preizin/internal/domain/permission"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) FindByID(uid uuid.UUID) (*permissiondomain.PermissionEntity, error) {

	var permission permissionmodel.PermissionModel
	if err := r.db.Where("id = ?", uid).First(&permission).
		Error; err != nil {
		return nil, err
	}

	return permissionmapper.PermissionToDomain(&permission), nil

}
