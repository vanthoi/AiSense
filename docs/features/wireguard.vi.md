# WireGuard: vào từ xa và nối hai nơi

[Mọi tính năng](../FEATURES.vi.md) · [English](wireguard.md)

**Menu:** VPN: WireGuard, Site-to-site. Không cần cài thêm gói.

## Từ điện thoại hoặc laptop
1. Bật VPN, bấm **Thêm thiết bị**, rồi Áp dụng.
2. Quét mã QR bằng ứng dụng WireGuard (máy tính thì tải file cấu hình).

## IPv6
Chọn **IPv6 cho thiết bị**: địa chỉ tự tạo, hoặc lấy từ dải nhà mạng cấp cho WAN. Một mã QR mang cả hai loại. Mỗi thiết bị chọn:
- **Được cấp gì:** IPv4 và IPv6, chỉ IPv4, IPv6 qua VPN còn IPv4 đi ngoài, hoặc chỉ IPv6 và chặn IPv4 (điện thoại; máy tính vẫn giữ IPv4 riêng).
- **Kết nối về bằng đường nào:** IPv4, hoặc IPv6 bằng tên miền hay địa chỉ bạn nhập riêng (ví dụ tên Dynamic DNS có bản ghi IPv6). Đường IPv6 chỉ dùng được ở mạng có IPv6.

Quy tắc và NAT cần cho việc này tự tạo, tự gỡ. Nếu lấy địa chỉ từ WAN thì khi nhà mạng đổi dải phải quét lại mã.

Mỗi thiết bị: chỉ mạng nội bộ (game và web vẫn đi thẳng) hoặc tất cả, và có được mở trang quản trị không. Có thể tắt một thiết bị mà không xóa. Mỗi thiết bị một mục.

## Nối hai nơi
Đầu bên kia có thể là AiSense, pfSense hoặc WireGuard bất kỳ. AiSense hiện sẵn đoạn chữ để dán sang bên kia. Nhập các mạng phía sau nó và chọn nó được vào đâu. Tên miền được theo dõi khi đổi địa chỉ; lưu lượng sang bên kia không bao giờ đi ra ngoài không mã hóa. Chỉ IPv4.

Khóa được mã hóa trên đĩa và nằm trong file sao lưu.
