package handler

import "time"

// RegisterRequest: DTO cho đăng ký user
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

// LoginRequest: DTO cho đăng nhập
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse: Trả về khi đăng nhập thành công
type AuthResponse struct {
	Token string       `json:"token"`
	User  *UserSafeDTO `json:"user"`
}

// UserSafeDTO: Thông tin user trả về cho client (ẩn trường nhạy cảm)
type UserSafeDTO struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	FullName  string    `json:"full_name,omitempty"`
	Avatar    string    `json:"avatar,omitempty"`
	IsActive  bool      `json:"is_active"`
	LastLogin time.Time `json:"last_login,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ListUsersResponse: Trả về danh sách user và tổng số
type ListUsersResponse struct {
	Users []UserSafeDTO `json:"users"`
	Total int           `json:"total"`
}

// ChangePasswordRequest: Đổi mật khẩu
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// TwoFactorRequest: Yêu cầu xác thực 2 lớp (OTP)
type TwoFactorRequest struct {
	UserID int64  `json:"user_id"`
	OTP    string `json:"otp"`
}

// TwoFactorSetupResponse: Trả về khi bật xác thực 2 lớp
type TwoFactorSetupResponse struct {
	QRCodeURL string `json:"qr_code_url"`
	Secret    string `json:"secret"`
}

// EmailVerificationRequest: Yêu cầu xác thực email
type EmailVerificationRequest struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

// EmailVerificationResponse: Trả về khi xác thực email thành công
type EmailVerificationResponse struct {
	Verified bool   `json:"verified"`
	Message  string `json:"message"`
}

// RoleDTO: Thông tin role trả về cho client
type RoleDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Desc string `json:"description"`
}

// ErrorResponse: Chuẩn hóa phản hồi lỗi REST
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// Giải thích mở rộng:
// - Thêm DTO cho xác thực 2 lớp (TwoFactor), xác thực email, phân quyền (RoleDTO), phản hồi lỗi chuẩn REST
// - Giúp API bảo mật, rõ ràng, dễ tích hợp frontend/mobile

// Giải thích:
// - DTO giúp tách biệt domain với request/response, tránh lộ trường nhạy cảm
// - Dễ validate, dễ mở rộng, chuẩn RESTful
