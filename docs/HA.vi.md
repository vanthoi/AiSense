# Dự phòng (hai tường lửa)

[README](../README.vi.md) · [English](HA.md)

**Menu:** Hệ thống, Dự phòng (HA). Tường lửa dự phòng dùng chung địa chỉ với tường lửa chính ở mỗi mạng nội bộ (và ở WAN có địa chỉ tĩnh). Tường lửa chính hỏng thì tường lửa dự phòng tiếp quản trong vài giây, giữ cả kết nối đang mở.

## Thiết lập
1. Trên cả hai, thêm một card riêng để nối hai bên, địa chỉ tĩnh (ví dụ 10.255.255.1/30 và 10.255.255.2/30).
2. Trên cả hai, bật dự phòng: chính hay dự phòng, đường nối, địa chỉ bên kia và cùng các địa chỉ chung. Rồi **ghép đôi**: chép **Mã của máy này** của mỗi máy vào ô **Mã của máy bên kia** trên máy còn lại. Không dùng mật khẩu chung: mỗi máy có khóa riêng, hai bên nói chuyện qua TLS 1.3 cổng 3781 chỉ trên đường nối.
3. Trên tường lửa chính, chọn phần cần chép sang: quy tắc, alias, NAT, lịch, băng thông, DHCP, DNS, người dùng, VPN, chặn danh sách và chống tấn công, dịch vụ khác. Nên sửa các phần đó trên tường lửa chính. Nếu chúng bị sửa trên máy dự phòng (kể cả khi máy chính đang tắt), máy chính dừng chép và báo. **Chiều đồng bộ** mặc định là một chiều: không lấy gì từ máy dự phòng, chỉ ghi đè lại. Đặt hai chiều thì được giữ của máy dự phòng hoặc **gộp** (thêm mục mới sau khi bạn duyệt, hỏi từng mục bị sửa, bị xóa hay trùng tên). Bản bị thay được lưu vào lịch sử. Địa chỉ, card, tên máy, admin và cài đặt HA không bao giờ chép.

## Cách hoạt động
- Khóa ghép đôi thuộc về từng máy, không nằm trong bản sao lưu: thay máy hay cài lại từ đầu thì chép mã mới sang máy kia (đồng bộ giữa các nơi cũng vậy).
- Cặp cài từ trước 0.22.5 phải ghép đôi một lần sau khi cập nhật; trước đó cấu hình không được chép.
- Tường lửa có WAN mất tín hiệu nhường cho tường lửa còn tín hiệu.
- Chế độ bảo trì để chủ động nhường.
- Tường lửa chính có lại thì giành lại quyền, hoặc để tường lửa dự phòng tiếp tục.
- Máy đã nhận IP và VPN nối hai nơi đi theo bên đang làm chủ.

Chưa hỗ trợ: địa chỉ IPv6 chung, và WAN còn tín hiệu nhưng mất Internet. Hai bên dùng cùng phiên bản AiSense.
