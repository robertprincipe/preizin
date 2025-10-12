package role

import (
	rolemodel "preizin/internal/adapter/persistence/model/role"
	roledomain "preizin/internal/domain/role"
)

func RoleToModel(r *roledomain.RoleEntity) *rolemodel.RoleModel {
	return &rolemodel.RoleModel{
		ID:   r.ID,
		Name: r.Name,
	}
}

func RoleToDomain(r *rolemodel.RoleModel) *roledomain.RoleEntity {
	return &roledomain.RoleEntity{
		ID:   r.ID,
		Name: r.Name,
	}
}
