package permission

import (
	permissionmodel "preizin/internal/adapter/persistence/model/permission"
	permissiondomain "preizin/internal/domain/permission"
)

func PermissionToModel(r *permissiondomain.PermissionEntity) *permissionmodel.PermissionModel {
	return &permissionmodel.PermissionModel{
		ID:   r.ID,
		Name: r.Name,
	}
}

func PermissionToDomain(r *permissionmodel.PermissionModel) *permissiondomain.PermissionEntity {
	return &permissiondomain.PermissionEntity{
		ID:   r.ID,
		Name: r.Name,
	}
}
