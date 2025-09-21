package events

import (
	"context"
	"time"
)

// Định nghĩa các sự kiện domain cho user-service

// UserRegisteredEvent: Sự kiện khi user đăng ký thành công
type UserRegisteredEvent struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	Timestamp time.Time `json:"timestamp"`
}

// EmailVerifiedEvent: Sự kiện khi user xác thực email
type EmailVerifiedEvent struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	Timestamp time.Time `json:"timestamp"`
}

// PasswordChangedEvent: Sự kiện khi user đổi mật khẩu
type PasswordChangedEvent struct {
	UserID    int64     `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

// TwoFactorEnabledEvent: Sự kiện khi user bật xác thực 2 lớp
type TwoFactorEnabledEvent struct {
	UserID    int64     `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

// EventPublisher interface cho publish event
type EventPublisher interface {
	Publish(ctx context.Context, event interface{}) error
}
