package user

import (
	usermapper "preizin/internal/adapter/persistence/mapper/user"
	usermodel "preizin/internal/adapter/persistence/model/user"
	userdomain "preizin/internal/domain/user"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func (r *UserRepository) Save(u *userdomain.UserEntity) error {
	m := usermodel.UserModel{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Password: u.Password,
	}
	if err := r.db.Create(&m).Error; err != nil {
		return err
	}
	u.ID = m.ID
	return nil
}

func (r *UserRepository) FindByID(id uuid.UUID) (*userdomain.UserEntity, error) {
	var m usermodel.UserModel
	if err := r.db.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return usermapper.UserToDomain(&m), nil
}

func (r *UserRepository) FindByUsername(username string) (*userdomain.UserEntity, error) {
	var m usermodel.UserModel
	if err := r.db.First(&m, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return usermapper.UserToDomain(&m), nil
}

func (r *UserRepository) ExistsUsername(username string) (bool, error) {
	var count int64
	if err := r.db.Model(&usermodel.UserModel{}).
		Where("username = ?", username).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *UserRepository) ExistsEmail(email string) (bool, error) {
	var count int64
	if err := r.db.Model(&usermodel.UserModel{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// var _ userdomain.Repository = (*UserRepository)(nil)
func (r *UserRepository) GetPermissionsByUserID(userID uuid.UUID) ([]string, error) {
	var names []string
	err := r.db.
		Table("permissions p").
		Select("DISTINCT p.name").
		Joins("JOIN role_permissions rp ON rp.permission_model_id = p.id").
		Joins("JOIN roles r ON r.id = rp.role_model_id").
		Joins("JOIN users u ON u.role_id = r.id").
		Where("u.id = ?", userID).
		Scan(&names).Error
	if err != nil {
		return nil, err
	}
	return names, nil
}
