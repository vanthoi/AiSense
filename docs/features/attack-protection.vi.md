# Chống tấn công

[Mọi tính năng](../FEATURES.vi.md) · [English](attack-protection.md)

**Menu:** Tường lửa, Chống tấn công. Chỉ dùng nftables, không cài thêm gói.

- Trang trả lời câu "mạng của tôi có an toàn không?", kèm số gói bị chặn mỗi phút.
- Rê chuột hoặc chạm vào một phút trên biểu đồ để biết địa chỉ nào bị cấm lúc đó, vì sao, và loại gói bị chặn.
- Khóa một thời gian kẻ dò quét cổng và dò mật khẩu trên WAN; tái phạm thì khóa lâu hơn.
- Máy trong LAN dò mật khẩu bị cấm SSH và đăng nhập (Internet vẫn dùng được).
- Giới hạn cho cổng đã mở: số kết nối mới và đang mở của mỗi địa chỉ, tổng số kết nối mới.
- **Khóa một địa chỉ** bằng tay, **cách ly một máy khỏi Internet**, và danh sách địa chỉ không bao giờ khóa.
- Cảnh báo khi bị dội gói, đăng nhập nhiều, tăng đột biến.
- Có cả IPv6: kẻ tấn công bị khóa cả dải /64.
- Phát hiện xâm nhập (IDS) là plugin Suricata: cảnh báo, và chặn địa chỉ tấn công nếu bạn bật. Phải chọn card cần theo dõi trong cài đặt plugin. Khác với Chống tấn công (xét hành vi kết nối từ WAN), Suricata đọc nội dung gói và thấy cả máy trong mạng gọi ra ngoài; nó không thay được Chống tấn công.
- Tấn công làm nghẽn cả đường truyền thì chỉ nhà mạng chặn được.
- **Máy trong LAN hoặc VLAN dò cổng tường lửa** (từ bản 0.22.5): thử quá ngưỡng số cổng trong một phút thì mất đường vào tường lửa 15 phút, vẫn giữ DHCP, DNS và Internet. Cổng Quản lý, địa chỉ tin cậy và địa chỉ được quản trị không bị cấm. Tắt được ở cài đặt Chống tấn công.
