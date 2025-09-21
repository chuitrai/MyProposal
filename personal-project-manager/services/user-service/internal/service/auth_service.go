package service

import (
	"errors"
	"services/user-service/internal/domain"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// AuthServiceInterface định nghĩa các hàm xác thực/JWT
type AuthServiceInterface interface {
	GenerateToken(user *domain.User) (string, error)
	ParseToken(tokenStr string) (*domain.User, error)
}

// AuthService triển khai AuthServiceInterface
type AuthService struct {
	jwtSecret   string
	tokenExpiry time.Duration
	jwtKey      []byte
	userRepo    domain.UserSafeDTO // Giả sử có UserRepository để truy vấn user nếu cần
}

// NewAuthService khởi tạo AuthService với secret và thời hạn token
func NewAuthService(secret string, expiry time.Duration) *AuthService {
	return &AuthService{jwtSecret: secret, tokenExpiry: expiry, jwtKey: []byte(secret), userRepo: domain.UserSafeDTO{}}
}

// GenerateToken: sinh JWT cho user
func (s *AuthService) GenerateToken(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(s.tokenExpiry).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// ParseToken: kiểm tra và giải mã JWT, trả về thông tin user tối thiểu
func (s *AuthService) ParseToken(tokenStr string) (*domain.User, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	user := &domain.User{
		ID:    int64(claims["user_id"].(float64)),
		Email: claims["email"].(string),
		Role:  claims["role"].(string),
	}
	return user, nil
}

// Giải thích:
// - AuthService tách riêng logic xác thực, sinh và kiểm tra JWT, giúp dễ test, dễ thay đổi thuật toán hoặc secret
// - GenerateToken sinh JWT chứa user_id, email, role, thời hạn
// - ParseToken kiểm tra token, giải mã, trả về thông tin user tối thiểu (không truy vấn DB)
// - Có thể mở rộng: refresh token, revoke, xác thực 2 lớp, v.v.
