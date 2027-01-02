# DHCP

[Mọi tính năng](../FEATURES.vi.md) · [English](dhcp.md)

**Menu:** Dịch vụ: DHCP Server, DHCPv6 Server, Router Advertisement, DHCP Relay. Trạng thái: Máy đã nhận IP.

- Cấp địa chỉ, gateway và DNS cho máy trong từng LAN.
- Dải địa chỉ, thời hạn thuê, gateway hoặc DNS khác nếu cần, tên miền nội bộ.
- **IP cố định** theo địa chỉ MAC, kèm tên máy. Trong danh sách máy đã nhận IP, một nút là cố định địa chỉ. Danh sách xếp theo IP, có ô tìm, cho biết máy nào còn bật. Tên, IP và MAC lấy sẵn từ máy đang dùng.
- Trong danh sách máy đã nhận IP (từ bản 0.22.7): nút **Mở web** cho máy có trang ở cổng 80 hoặc 443, nút **Đánh thức** cho máy tính đang tắt (loại máy được đoán như trên sơ đồ mạng, sửa được ở đó; máy đã lưu trong Wake-on-LAN luôn có nút).
- **Chặn máy:** chặn các địa chỉ MAC chọn trước, hoặc chỉ cấp cho máy đã cố định IP; trong danh sách máy đã nhận IP chặn được theo MAC hoặc theo IP.
- LAN bật DHCP thì hỏi được DNS (và hỏi giờ, khi bật máy chủ giờ) mà không cần tự mở quy tắc; quy tắc chặn của bạn vẫn được xét trước.
- **DHCPv6 Server** và **Router Advertisement** cho IPv6.
- **Relay** (IPv4 và IPv6) tới máy chủ DHCP ở mạng khác: nhiều máy chủ, circuit ID và agent ID (option 82), interface ID (option 18).
