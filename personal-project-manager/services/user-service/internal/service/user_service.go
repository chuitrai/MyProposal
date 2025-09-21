package service

import (
	"errors"
	"services/user-service/internal/domain"
	"services/user-service/internal/repository"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// UserServiceInterface định nghĩa các hàm nghiệp vụ cho user
type UserServiceInterface interface {
	Register(user *domain.User, password string) error
	Login(email, password string) (*domain.User, error)
	GetUserByID(id int64) (*domain.User, error)
	UpdateProfile(user *domain.User) error
	SetActive(id int64, active bool) error
	ListUsers(limit, offset int) ([]domain.User, error)
	CountUsers() (int, error)
}

// UserService triển khai UserServiceInterface, inject repository
type UserService struct {
	repo repository.UserRepositoryInterface
}

// NewUserService khởi tạo service với repository
func NewUserService(repo repository.UserRepositoryInterface) *UserService {
	return &UserService{repo: repo}
}

// Register: đăng ký user mới, hash password, kiểm tra email trùng
func (s *UserService) Register(user *domain.User, password string) error {
	exists, err := s.repo.IsEmailExists(user.Email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("email already exists")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hash)
	user.IsActive = true
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	return s.repo.CreateUser(user)
}

// Login: xác thực user bằng email và password
func (s *UserService) Login(email, password string) (*domain.User, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !user.IsActive {
		return nil, errors.New("user is inactive")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid email or password")
	}
	// Cập nhật last_login
	_ = s.repo.UpdateLastLogin(user.ID)
	return user, nil
}

// GetUserByID: lấy user theo id
func (s *UserService) GetUserByID(id int64) (*domain.User, error) {
	return s.repo.GetUserByID(id)
}

// UpdateProfile: cập nhật thông tin user (trừ password)
func (s *UserService) UpdateProfile(user *domain.User) error {
	user.UpdatedAt = time.Now()
	return s.repo.UpdateUser(user)
}

// SetActive: đổi trạng thái active của user
func (s *UserService) SetActive(id int64, active bool) error {
	return s.repo.SetUserActive(id, active)
}

// ListUsers: phân trang user
func (s *UserService) ListUsers(limit, offset int) ([]domain.User, error) {
	return s.repo.ListUsers(limit, offset)
}

// CountUsers: đếm tổng số user
func (s *UserService) CountUsers() (int, error) {
	return s.repo.CountUsers()
}

// Giải thích:
// - Interface giúp dễ test/mock, tách biệt contract và triển khai
// - Service inject repository qua constructor (DI), không phụ thuộc cụ thể vào DB
// - Các hàm nghiệp vụ: đăng ký (hash password), đăng nhập (so sánh hash), lấy user, cập nhật, phân trang, đếm tổng
// - Có thể mở rộng thêm các hàm đổi mật khẩu, xác thực 2 lớp, phân quyền, v.v.
