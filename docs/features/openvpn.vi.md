# OpenVPN

[Mọi tính năng](../FEATURES.vi.md) · [English](openvpn.md)

**Menu:** VPN, OpenVPN. Gói `openvpn` chỉ cài khi bạn bật.

- **Máy chủ:** chứng chỉ tạo ngay tại máy; mỗi người một file `.ovpn`. Chọn UDP hoặc TCP, mã hóa, hàm băm, phiên bản TLS. Chỉ mạng nội bộ hoặc tất cả; ai được mở trang quản trị.
- **Kết nối tới máy chủ khác:** nạp file `.ovpn` của máy chủ nơi khác để LAN vào được mạng phía sau nó.
- Xem ai đang kết nối.

IPv6 chạy chung đường hầm: địa chỉ tự tạo hoặc lấy từ WAN, mỗi người chọn loại nào đi qua VPN và kết nối về bằng đường nào.

Từng người dùng có thể bật hỏi mật khẩu ngoài tệp. Sai mười lần thì người đó bị chặn mười phút.
