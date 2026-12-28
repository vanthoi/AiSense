# Nhiều WAN và định tuyến

[Mọi tính năng](../FEATURES.vi.md) · [English](multi-wan.md)

**Menu:** Hệ thống, Định tuyến. Trạng thái: Trạng thái, Gateways.

- WAN thứ hai tự thay khi đường chính mất cáp hoặc mất Internet. Mỗi gateway có địa chỉ theo dõi, hiện độ trễ và tỉ lệ mất gói.
- **Gateway mặc định:** tự động (WAN đầu tiên còn chạy, có lại thì quay về), một nhóm, hoặc chỉ một WAN.
- **Nhóm gateway:** bậc (tier) và trọng số. Bậc thấp dùng trước; cùng bậc thì chia tải.
- **Giữ kết nối:** mỗi máy đi cố định một WAN khi chia tải.
- **Theo luật:** luật tường lửa chọn gateway, có thể bắt buộc chỉ đi đường đó.
- **Route tĩnh** tới các mạng sau router khác.
- Nhiều kết nối PPPoE, mỗi đường quay số riêng.
- Mở cổng, trang quản trị và VPN trả lời được trên mọi WAN.
- Cần OSPF hoặc BGP thì cài plugin.
