package repository

import (
	"context"
	usermodel "preizin/internal/adapter/persistence/model/user"
	userrepo "preizin/internal/adapter/repository/user"
	userdomain "preizin/internal/domain/user"

	todomodel "preizin/internal/adapter/persistence/model/todo"
	todorepo "preizin/internal/adapter/repository/todo"
	tododomain "preizin/internal/domain/todo"

	permissionmodel "preizin/internal/adapter/persistence/model/permission"
	permissionrepo "preizin/internal/adapter/repository/permission"
	permissiondomain "preizin/internal/domain/permission"

	rolemodel "preizin/internal/adapter/persistence/model/role"
	rolerepo "preizin/internal/adapter/repository/role"
	roledomain "preizin/internal/domain/role"

	tenantmodel "preizin/internal/adapter/persistence/model/tenant"
	tenantrepo "preizin/internal/adapter/repository/tenant"
	tenantdomain "preizin/internal/domain/tenant"

	"go.uber.org/fx"
	"gorm.io/gorm"
)

func RegisterMigration(lc fx.Lifecycle, db *gorm.DB) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return db.AutoMigrate(
				&tenantmodel.TenantModel{},
				&rolemodel.RoleModel{},
				&permissionmodel.PermissionModel{},
				&usermodel.UserModel{},
				&todomodel.TodoModel{},
			)
		},
	})
}

var Module = fx.Options(
	fx.Provide(
		userrepo.NewUserRepository,
		fx.Annotate(userrepo.NewUserRepository, fx.As(new(userdomain.Repository))),
		todorepo.NewTodoRepository,
		fx.Annotate(todorepo.NewTodoRepository, fx.As(new(tododomain.Repository))),

		permissionrepo.NewPermissionRepository,
		fx.Annotate(permissionrepo.NewPermissionRepository, fx.As(new(permissiondomain.Repository))),

		rolerepo.NewRoleRepository,
		fx.Annotate(rolerepo.NewRoleRepository, fx.As(new(roledomain.Repository))),

		tenantrepo.NewTenantRepository,
		fx.Annotate(tenantrepo.NewTenantRepository, fx.As(new(tenantdomain.Repository))),
	),
	fx.Invoke(RegisterMigration),
)
