package auth

import (
	"golang.org/x/crypto/bcrypt"
	authdomain "preizin/internal/domain/auth"
	userdomain "preizin/internal/domain/user"
	"preizin/internal/shared"
	"preizin/internal/shared/errs"
	"strings"
)

type service struct {
	userRepo userdomain.Repository
	jwt      *shared.JWT
}

func NewService(u userdomain.Repository, j *shared.JWT) authdomain.Service {
	return &service{userRepo: u, jwt: j}
}

func (r *service) Register(username, email, password string) error {

	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	if ok, _ := r.userRepo.ExistsUsername(username); ok {
		return errs.ErrDuplicateUsername
	}
	if ok, _ := r.userRepo.ExistsEmail(email); ok {
		return errs.ErrDuplicateEmail
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return r.userRepo.Save(&userdomain.UserEntity{
		Username: username, Email: email, Password: string(hash),
	})
}

func (r *service) Login(username, password string) (string, error) {
	u, err := r.userRepo.FindByUsername(username)
	if err != nil {
		return "", err
	}

	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return "", errs.ErrInvalidCredential
	}

	// ← AQUÍ: permisos del rol del usuario
	permissions, err := r.userRepo.GetPermissionsByUserID(u.ID)
	if err != nil {
		return "", err
	}

	// (opcional) si permites login sin permisos, normaliza a slice vacío
	if permissions == nil {
		permissions = []string{}
	}

	token, err := r.jwt.IssueToken(shared.Claims{
		UserID:      u.ID,
		Name:        u.Username,
		Permissions: permissions,
	})
	if err != nil {
		return "", err
	}

	return token, nil
}
