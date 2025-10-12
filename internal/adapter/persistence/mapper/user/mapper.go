package user

import (
	usermodel "preizin/internal/adapter/persistence/model/user"
	domainuser "preizin/internal/domain/user"
)

func UserToModel(r *domainuser.UserEntity) *usermodel.UserModel {
	return &usermodel.UserModel{
		ID:       r.ID,
		Username: r.Username,
		Email:    r.Email,
	}
}

func UserToDomain(r *usermodel.UserModel) *domainuser.UserEntity {
	return &domainuser.UserEntity{
		ID:       r.ID,
		Username: r.Username,
		Email:    r.Email,
		Password: r.Password,
		Status:   r.Status,
	}
}
