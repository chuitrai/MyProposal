package handler

import (
	"encoding/json"
	"net/http"
	"services/user-service/internal/domain"
	"services/user-service/internal/service"
	"strconv"
)

// UserHandler xử lý các HTTP request liên quan đến user
type UserHandler struct {
	userService     service.UserServiceInterface
	passwordService service.PasswordServiceInterface
	authService     service.AuthServiceInterface
}

// NewUserHandler khởi tạo handler với các service
func NewUserHandler(userSvc service.UserServiceInterface, passSvc service.PasswordServiceInterface, authSvc service.AuthServiceInterface) *UserHandler {
	return &UserHandler{
		userService:     userSvc,
		passwordService: passSvc,
		authService:     authSvc,
	}
}

// RegisterHandler: Đăng ký user mới
func (h *UserHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.passwordService.ValidatePassword(req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	user := &domain.User{
		Email:    req.Email,
		FullName: req.FullName,
		Role:     "user",
	}
	hash, err := h.passwordService.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}
	user.Password = hash
	if err := h.userService.Register(user, req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user.ToSafeDTO())
}

// LoginHandler: Đăng nhập, trả về JWT
func (h *UserHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	user, err := h.userService.Login(req.Email, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	token, err := h.authService.GenerateToken(user)
	if err != nil {
		http.Error(w, "token error", http.StatusInternalServerError)
		return
	}
	resp := struct {
		Token string              `json:"token"`
		User  *domain.UserSafeDTO `json:"user"`
	}{Token: token, User: user.ToSafeDTO()}
	json.NewEncoder(w).Encode(resp)
}

// GetUserHandler: Lấy thông tin user theo id (GET /users/{id})
func (h *UserHandler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	user, err := h.userService.GetUserByID(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user.ToSafeDTO())
}

// ListUsersHandler: Phân trang user (GET /users?limit=10&offset=0)
func (h *UserHandler) ListUsersHandler(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	users, err := h.userService.ListUsers(limit, offset)
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	var safeUsers []domain.UserSafeDTO
	for _, u := range users {
		safeUsers = append(safeUsers, *u.ToSafeDTO())
	}
	json.NewEncoder(w).Encode(safeUsers)
}

// UpdateProfileHandler: Cập nhật thông tin user (PUT /users/{id})
func (h *UserHandler) UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	var req domain.User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.userService.UpdateProfile(&req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(req.ToSafeDTO())
}

// Giải thích:
// - Handler nhận request, parse dữ liệu, gọi service, trả về response JSON
// - Inject service qua constructor, dễ test/mock
// - Có thể mở rộng thêm các handler: đổi mật khẩu, xác thực 2 lớp, phân quyền, v.v.
