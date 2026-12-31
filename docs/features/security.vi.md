# AiSense tự bảo vệ

[Mọi tính năng](../FEATURES.vi.md) · [English](security.md)

**Menu:** Hệ thống, Cài đặt chung (tab SSH); Chẩn đoán, Kiểm tra rule.

- Trang quản trị chạy HTTPS cổng 8443; quản trị từ WAN đóng, trừ khi bạn mở.
- Máy chủ web chạy bằng người dùng không có quyền; phần đổi tường lửa chỉ nhận qua socket nội bộ và kiểm tra từng yêu cầu.
- Giới hạn đăng nhập sai; mật khẩu lưu dạng băm, key và mật khẩu nhà cung cấp lưu mã hóa.
- **SSH:** tắt, chỉ dùng key hoặc cả mật khẩu, đổi cổng, key theo tài khoản. Đổi làm mình bị khóa thì tự quay lại.
- **Khóa SSH:** khóa có sẵn trong các tài khoản Ubuntu được liệt kê trên trang SSH; bạn chấp nhận từng khóa bằng tay, từ đó chỉ khóa trong danh sách được nhận. Khóa lạ được cảnh báo (chuông, Tổng quan, thông báo) và xóa được khỏi Ubuntu ngay tại đó.
- Đăng nhập SSH và lệnh chạy quyền root được ghi thêm vào tệp riêng, ép xuống đĩa ngay.
- **Chứng chỉ:** tự ký mặc định, dùng của bạn, hoặc Let's Encrypt xác minh bằng DNS (chưa thử với tên miền thật).
- **Kiểm tra rule:** mỗi phút so lại rule; ai sửa từ ngoài thì khôi phục và báo. Không chặn được người đã có quyền root.
- Bản cập nhật Ubuntu lỗi thì tự quay lại, kể cả khi mất mạng. Không nạp được rule thì WAN giữ tắt chứ không mở toang.
