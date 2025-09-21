package handler

import (
	"encoding/json"
	"net/http"
	"services/user-service/internal/service"
)

// AuthHandler xử lý các HTTP request xác thực nâng cao (email, 2FA, refresh token)
type AuthHandler struct {
	authService     service.AuthServiceInterface
	passwordService service.PasswordServiceInterface
}

// NewAuthHandler khởi tạo handler với các service
func NewAuthHandler(authSvc service.AuthServiceInterface, passSvc service.PasswordServiceInterface) *AuthHandler {
	return &AuthHandler{
		authService:     authSvc,
		passwordService: passSvc,
	}
}

// VerifyEmailHandler: Xác thực email qua token
func (h *AuthHandler) VerifyEmailHandler(w http.ResponseWriter, r *http.Request) {
	var req EmailVerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	// TODO: kiểm tra token, cập nhật trạng thái email_verified trong DB
	// Giả lập thành công
	resp := EmailVerificationResponse{Verified: true, Message: "Email verified successfully"}
	json.NewEncoder(w).Encode(resp)
}

// TwoFactorSetupHandler: Bật xác thực 2 lớp, trả về QR code/secret
func (h *AuthHandler) TwoFactorSetupHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: sinh secret, QR code, lưu vào DB
	resp := TwoFactorSetupResponse{QRCodeURL: "https://example.com/qr.png", Secret: "SECRET123"}
	json.NewEncoder(w).Encode(resp)
}

// TwoFactorVerifyHandler: Xác thực OTP 2 lớp
func (h *AuthHandler) TwoFactorVerifyHandler(w http.ResponseWriter, r *http.Request) {
	var req TwoFactorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	// TODO: kiểm tra OTP, cập nhật trạng thái mfa_enabled
	// Giả lập thành công
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "2FA verified"})
}

// RefreshTokenHandler: Làm mới JWT (nếu dùng refresh token)
func (h *AuthHandler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: kiểm tra refresh token, sinh access token mới
	json.NewEncoder(w).Encode(map[string]string{"token": "new.jwt.token"})
}

// Giải thích:
// - AuthHandler tách riêng các tác vụ xác thực nâng cao: xác thực email, 2FA, refresh token
// - Inject service qua constructor, dễ test/mock
// - Có thể mở rộng thêm các handler: quên mật khẩu, revoke token, v.v.
