package service

import (
	"errors"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

// PasswordServiceInterface định nghĩa các hàm xử lý mật khẩu
type PasswordServiceInterface interface {
	HashPassword(password string) (string, error)
	CheckPassword(hash, password string) error
	ValidatePassword(password string) error
}

// PasswordService triển khai PasswordServiceInterface
type PasswordService struct{}

func NewPasswordService() *PasswordService {
	return &PasswordService{}
}

// HashPassword: mã hóa mật khẩu bằng bcrypt
func (s *PasswordService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword: kiểm tra mật khẩu với hash
func (s *PasswordService) CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// ValidatePassword: kiểm tra độ mạnh mật khẩu (ít nhất 8 ký tự, có chữ hoa, số, ký tự đặc biệt)
func (s *PasswordService) ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	var (
		upper   = regexp.MustCompile(`[A-Z]`)
		digit   = regexp.MustCompile(`[0-9]`)
		special = regexp.MustCompile(`[!@#\$%\^&\*]`)
	)
	if !upper.MatchString(password) {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !digit.MatchString(password) {
		return errors.New("password must contain at least one digit")
	}
	if !special.MatchString(password) {
		return errors.New("password must contain at least one special character (!@#$%^&*)")
	}
	return nil
}

// Giải thích:
// - Tách logic xử lý mật khẩu giúp dễ test, dễ mở rộng (ví dụ: thêm xác thực 2 lớp, đổi thuật toán hash)
// - ValidatePassword giúp tăng bảo mật, ép user dùng mật khẩu mạnh
