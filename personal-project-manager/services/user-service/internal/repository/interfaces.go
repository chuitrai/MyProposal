package repository

import "services/user-service/internal/domain"

type UserRepositoryInterface interface {
	CreateUser(user *domain.User) error
	GetUserByID(id int64) (*domain.User, error)
	GetUserByEmail(email string) (*domain.User, error)
	UpdateUser(user *domain.User) error
	DeleteUser(id int64) error
	ListUsers(limit, offset int) ([]domain.User, error)
	SetUserActive(id int64, active bool) error
	UpdateLastLogin(id int64) error
	GetUserRoles(userID int64) ([]string, error)
	AddRoleToUser(userID int64, roleName string) error
	RemoveRoleFromUser(userID int64, roleName string) error
	IsEmailExists(email string) (bool, error)
	CountUsers() (int, error)
}
