# AiSense tự bảo vệ

[Mọi tính năng](../FEATURES.vi.md) · [English](security.md)

**Menu:** Hệ thống, Cài đặt chung (tab SSH); Chẩn đoán, Kiểm tra rule.

- Trang quản trị chạy HTTPS cổng 8443; quản trị từ WAN đóng, trừ khi bạn mở.
- Máy chủ web chạy bằng người dùng không có quyền; phần đổi tường lửa chỉ nhận qua socket nội bộ và kiểm tra từng yêu cầu.
- Giới hạn đăng nhập sai; mật khẩu lưu dạng băm, key và mật khẩu nhà cung cấp lưu mã hóa.
- **SSH:** tắt, chỉ dùng key hoặc cả mật khẩu, đổi cổng, key theo tài khoản. Đổi làm mình bị khóa thì tự quay lại.
- **Chứng chỉ:** tự ký mặc định, dùng của bạn, hoặc Let's Encrypt xác minh bằng DNS (chưa thử với tên miền thật).
- **Kiểm tra rule:** mỗi phút so lại rule; ai sửa từ ngoài thì khôi phục và báo. Không chặn được người đã có quyền root.
- Bản cập nhật Ubuntu lỗi thì tự quay lại, kể cả khi mất mạng. Không nạp được rule thì WAN giữ tắt chứ không mở toang.
