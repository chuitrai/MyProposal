# Personal Project Manager - Microservices Architecture

## 🚀 Tổng quan

Dự án này là một hệ thống quản lý dự án cá nhân (Personal Project Manager) được xây dựng theo kiến trúc microservices, sử dụng các công nghệ hiện đại: Go, Node.js (NestJS), React, Docker, PostgreSQL, MongoDB, Redis, CI/CD, Kubernetes.

---

## 🏗️ Kiến trúc tổng thể

- **API Gateway (Go):** Quản lý traffic, xác thực JWT, rate limiting, circuit breaker.
- **User Service (Go):** Đăng ký, đăng nhập, xác thực, quản lý người dùng (PostgreSQL).
- **Project Service (Node.js/NestJS):** Quản lý dự án, lưu trữ trên MongoDB.
- **Frontend (React + TypeScript):** Giao diện người dùng hiện đại, quản lý state với Zustand.
- **Databases:** PostgreSQL (User), MongoDB (Project), Redis (cache/session).

---

## 🗂️ Cấu trúc thư mục

```
.
├── docker-compose.yml
├── Makefile
├── .env.example
├── README.md
├── services/
│   ├── api-gateway/
│   ├── user-service/
│   └── project-service/
├── frontend/
├── data/
│   └── migrations/
│       └── postgresql/
├── infrastructure/
│   └── kubernetes/
└── .github/
    └── workflows/
```

---

## ⚡ Khởi động nhanh

### 1. Chuẩn bị

- Cài đặt [Docker](https://www.docker.com/) và [Docker Compose](https://docs.docker.com/compose/)
- Tạo file `.env` từ mẫu `.env.example` và chỉnh sửa thông tin nếu cần

### 2. Chạy hệ thống

```bash
make up
```
Hoặc:
```bash
docker compose up -d
```

### 3. Dừng hệ thống

```bash
make stop
```

### 4. Xem logs

```bash
make logs
```

---

## 🔑 Biến môi trường

Tất cả thông tin cấu hình (database, redis, JWT secret, ...) đều được quản lý qua file `.env`.  
**Không commit thông tin nhạy cảm lên Git!**

---

## 🧩 Các thành phần chính

### API Gateway

- Xác thực JWT, middleware bảo mật
- Rate limiting, circuit breaker
- Routing đến các service bên trong

### User Service

- Đăng ký, đăng nhập, xác thực JWT
- Lưu mật khẩu đã hash (bcrypt)
- Migration SQL tự động khi khởi động

### Project Service

- REST API quản lý dự án
- Lưu trữ dữ liệu trên MongoDB
- Event-driven (có thể mở rộng)

### Frontend

- React + TypeScript, Zustand, Axios
- Quản lý đăng nhập, bảo vệ route, dashboard

---

## 🛠️ DevOps & CI/CD

- **Docker:** Đóng gói toàn bộ hệ thống, môi trường nhất quán
- **Makefile:** Tự động hóa lệnh build, run, logs, clean
- **GitHub Actions:** Pipeline kiểm tra, build, push image Docker
- **Kubernetes:** Manifest mẫu cho triển khai production

---

## 🛡️ Bảo mật & Best Practices

- Không lưu plain text password, dùng bcrypt
- Không hardcode secrets, dùng biến môi trường
- API Gateway là điểm kiểm soát duy nhất
- Health check cho từng service (`/health`)

---

## 📈 Mở rộng & Quan sát

- Logging chuẩn JSON cho phân tích log
- Health check, metrics cho Prometheus
- Có thể tích hợp thêm monitoring, alerting

---

## 📚 Tài liệu tham khảo

- [Docker Compose](https://docs.docker.com/compose/)
- [Go](https://golang.org/)
- [NestJS](https://nestjs.com/)
- [React](https://react.dev/)
- [Kubernetes](https://kubernetes.io/)
- [GitHub Actions](https://docs.github.com/en/actions)

---

## 💡 Đóng góp

Mọi ý kiến đóng góp, pull request đều được hoan nghênh!
