# Card mạng và interface

[Mọi tính năng](../FEATURES.vi.md) · [English](interfaces.md)

**Menu:** Interfaces, Assignments; sau đó mỗi interface một trang.

## Gán card
- Chọn card nào là WAN, LAN..., đổi chéo hai card, thêm hoặc bỏ interface. Không xác nhận sau khi bấm Áp dụng thì tự quay lại.
- Card được nhận theo địa chỉ MAC, đổi khe cắm không làm lẫn WAN và LAN. Cần ít nhất 2 card.
- Interface quản trị (tùy chọn) luôn giữ SSH và trang web, không dùng làm đường ra Internet.

## Kiểu kết nối
- WAN: DHCP, địa chỉ tĩnh hoặc PPPoE. LAN: địa chỉ tĩnh.
- Mỗi interface: bật/tắt, địa chỉ MAC (cho nhà mạng chỉ nhận thiết bị đã đăng ký), MTU, MSS, chặn nguồn private và bogon.
- PPPoE dùng MTU 1492; chạy được 1500 khi nhà mạng hỗ trợ RFC 4638. Rớt thì tự quay số lại.

## Cổng ghép từ card
Các thẻ trên trang gán card:
- **Nhóm interface:** một luật cho nhiều interface.
- **Wireless:** xem [Wi-Fi](wifi.vi.md).
- **VLANs:** mạng gắn thẻ, có ưu tiên 802.1p.
- **PPPs:** PPPoE trên card hoặc VLAN.
- **Bridges:** gộp nhiều card thành một LAN.
- **LAGGs:** nhiều dây tới một switch thành một đường: dự phòng, LACP (gộp băng thông) hoặc chia tải.
- **GREs / GIFs:** đường hầm tới router khác. Không mã hóa.
