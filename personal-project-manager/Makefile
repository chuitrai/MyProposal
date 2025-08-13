# Makefile cho Personal Project Manager

# Khởi động toàn bộ hệ thống (build nếu cần)
up:
	docker compose up -d

# Dừng toàn bộ hệ thống
stop:
	docker compose down

# Xem logs của tất cả service
logs:
	docker compose logs -f

# Xem logs của một service cụ thể, ví dụ: make logs_service SERVICE=api-gateway
logs_service:
	docker compose logs -f $(SERVICE)

# Build lại toàn bộ image
build:
	docker compose build

# Xóa toàn bộ volume và dữ liệu (cẩn thận!)
clean:
	docker compose down -v

# Kiểm tra trạng thái các container
ps:
	docker compose ps
