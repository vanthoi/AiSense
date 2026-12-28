# Chống tấn công

[Mọi tính năng](../FEATURES.vi.md) · [English](attack-protection.md)

**Menu:** Tường lửa, Chống tấn công. Chỉ dùng nftables, không cài thêm gói.

- Trang trả lời câu "mạng của tôi có an toàn không?", kèm số gói bị chặn mỗi phút.
- Khóa một thời gian kẻ dò quét cổng và dò mật khẩu trên WAN; tái phạm thì khóa lâu hơn.
- Máy trong LAN dò mật khẩu bị cấm SSH và đăng nhập (Internet vẫn dùng được).
- Giới hạn cho cổng đã mở: số kết nối mới và đang mở của mỗi địa chỉ, tổng số kết nối mới.
- **Khóa một địa chỉ** bằng tay, **cách ly một máy khỏi Internet**, và danh sách địa chỉ không bao giờ khóa.
- Cảnh báo khi bị dội gói, đăng nhập nhiều, tăng đột biến.
- Có cả IPv6: kẻ tấn công bị khóa cả dải /64.
- Phát hiện xâm nhập (IDS/IPS) là plugin Suricata.
- Tấn công làm nghẽn cả đường truyền thì chỉ nhà mạng chặn được.
