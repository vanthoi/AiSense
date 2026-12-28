# Dự phòng (hai tường lửa)

[README](../README.vi.md) · [English](HA.md)

**Menu:** Hệ thống, Dự phòng (HA). Tường lửa dự phòng dùng chung địa chỉ với tường lửa chính ở mỗi mạng nội bộ (và ở WAN có địa chỉ tĩnh). Tường lửa chính hỏng thì tường lửa dự phòng tiếp quản trong vài giây, giữ cả kết nối đang mở.

## Thiết lập
1. Trên cả hai, thêm một card riêng để nối hai bên, địa chỉ tĩnh (ví dụ 10.255.255.1/30 và 10.255.255.2/30).
2. Trên cả hai, bật dự phòng: chính hay dự phòng, đường nối, địa chỉ bên kia, cùng một mật khẩu chung (từ 10 ký tự) và cùng các địa chỉ chung.
3. Trên tường lửa chính, chọn phần cần chép sang: luật, alias, NAT, lịch, băng thông, DHCP, DNS, người dùng, VPN, chặn danh sách và chống tấn công, dịch vụ khác. Chỉ sửa các phần đó trên tường lửa chính. Địa chỉ, card, tên máy, admin và cài đặt HA không bao giờ chép.

## Cách hoạt động
- Tường lửa có WAN mất tín hiệu nhường cho tường lửa còn tín hiệu.
- Chế độ bảo trì để chủ động nhường.
- Tường lửa chính có lại thì giành lại quyền, hoặc để tường lửa dự phòng tiếp tục.
- Máy đã nhận IP và VPN nối hai nơi đi theo bên đang làm chủ.

Chưa hỗ trợ: địa chỉ IPv6 chung, và WAN còn tín hiệu nhưng mất Internet. Hai bên dùng cùng phiên bản AiSense.
