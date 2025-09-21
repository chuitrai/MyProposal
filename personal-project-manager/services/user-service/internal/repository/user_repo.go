package repository

import (
	"services/user-service/internal/domain"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *domain.User) error {
	query := `INSERT INTO users (email, password, role, full_name, avatar, is_active, created_at, updated_at) 
			  VALUES (:email, :password, :role, :full_name, :avatar, :is_active, NOW(), NOW()) RETURNING id`
	stmt, err := r.db.PrepareNamed(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	return stmt.Get(&user.ID, user)
}

func (r *UserRepository) GetUserByID(id int64) (*domain.User, error) {
	var user domain.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE email=$1", email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateUser(user *domain.User) error {
	query := `UPDATE users SET full_name=:full_name, avatar=:avatar, is_active=:is_active, updated_at=NOW() WHERE id=:id`
	_, err := r.db.NamedExec(query, user)
	return err
}

func (r *UserRepository) DeleteUser(id int64) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id=$1", id)
	return err
}

func (r *UserRepository) ListUsers(limit, offset int) ([]domain.User, error) {
	var users []domain.User
	err := r.db.Select(&users, "SELECT * FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2", limit, offset)
	return users, err
}

func (r *UserRepository) SetUserActive(id int64, active bool) error {
	_, err := r.db.Exec("UPDATE users SET is_active=$1, updated_at=NOW() WHERE id=$2", active, id)
	return err
}

func (r *UserRepository) UpdateLastLogin(id int64) error {
	_, err := r.db.Exec("UPDATE users SET last_login=NOW() WHERE id=$1", id)
	return err
}

func (r *UserRepository) GetUserRoles(userID int64) ([]string, error) {
	var roles []string
	query := `SELECT r.name FROM roles r
			  JOIN user_roles ur ON ur.role_id = r.id
			  WHERE ur.user_id = $1`
	err := r.db.Select(&roles, query, userID)
	return roles, err
}

func (r *UserRepository) AddRoleToUser(userID int64, roleName string) error {
	var roleID int
	err := r.db.Get(&roleID, "SELECT id FROM roles WHERE name=$1", roleName)
	if err != nil {
		return err
	}
	_, err = r.db.Exec("INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", userID, roleID)
	return err
}

func (r *UserRepository) RemoveRoleFromUser(userID int64, roleName string) error {
	var roleID int
	err := r.db.Get(&roleID, "SELECT id FROM roles WHERE name=$1", roleName)
	if err != nil {
		return err
	}
	_, err = r.db.Exec("DELETE FROM user_roles WHERE user_id=$1 AND role_id=$2", userID, roleID)
	return err
}

func (r *UserRepository) IsEmailExists(email string) (bool, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(1) FROM users WHERE email=$1", email)
	return count > 0, err
}

func (r *UserRepository) CountUsers() (int, error) {
	var count int
	err := r.db.Get(&count, "SELECT COUNT(1) FROM users")
	return count, err
}
