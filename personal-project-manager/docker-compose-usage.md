# Hướng dẫn sử dụng docker-compose cho Personal Project Manager

## 1. Yêu cầu
- Đã cài đặt Docker và Docker Compose trên máy tính.
- Đã clone source code về máy, đảm bảo có thư mục `personal-project-manager` và file `docker-compose.yml` trong đó.

## 2. Cách sử dụng

### Khởi động toàn bộ hệ thống
```bash
docker compose up -d
```
- Lệnh này sẽ build và chạy các service: Postgres, MongoDB, Redis, API Gateway, User Service.
- Các service sẽ chạy nền (detached mode).

### Xem logs của một service
```bash
docker compose logs -f api-gateway
```

### Dừng toàn bộ hệ thống
```bash
docker compose down
```

### Xây dựng lại khi thay đổi code
```bash
docker compose build
```

## 3. Thông tin các service
- **Postgres:** localhost:5432 (user: postgres, password: password)
- **MongoDB:** localhost:27017 (user: admin, password: password)
- **Redis:** localhost:6379
- **API Gateway:** localhost:8080
- **User Service:** localhost:8081

## 4. Lưu ý
- Có thể chỉnh sửa biến môi trường trong file `.env` hoặc trực tiếp trong `docker-compose.yml`.
- Nếu lần đầu chạy, Docker sẽ tự tạo volume để lưu dữ liệu database.
- Đảm bảo các Dockerfile của các service đã được cấu hình đúng.

## 5. Troubleshooting
- Nếu gặp lỗi port đã được sử dụng, hãy kiểm tra và dừng các container khác đang chiếm port đó.
- Kiểm tra logs bằng `docker compose logs <service>` để xem chi tiết lỗi.

