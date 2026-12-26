### Gọi API bằng Bruno

1. Khởi động API và PostgreSQL từ thư mục gốc bằng `docker compose -f docker-compose-dev.yml up -d --build --wait api`.
2. Trong Bruno, chọn **Open Collection**, mở thư mục [bruno/](bruno/) chứa `bruno.json` và chọn môi trường **Local**.
3. Gửi **Catalog → Health** để kiểm tra kết nối. Gửi **Authentication → Register** lần đầu hoặc **Login** nếu tài khoản đã tồn tại. Bruno tự lưu token trong phiên để dùng cho các yêu cầu tiếp theo.
4. Thử **Profile → My profile** hoặc **Cart and orders → Add to cart**. Sau khi thêm sản phẩm, chọn **Remove cart item** để xóa hoặc **Checkout** để đặt hàng và trừ tồn kho.

Nếu chạy cả bộ bằng Bruno CLI, hãy dùng email mới và bỏ qua hai yêu cầu có nhãn `manual` (xóa sản phẩm và đổi mật khẩu). Lệnh này tạo tài khoản, cập nhật hồ sơ, tải ảnh mẫu lên và đặt hàng trên API cục bộ.

```sh
cd bruno
bru run --env Local --env-var "email=bruno-$(date +%s)@example.com" --exclude-tags manual
```