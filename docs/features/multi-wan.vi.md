# Nhiều WAN và định tuyến

[Mọi tính năng](../FEATURES.vi.md) · [English](multi-wan.md)

**Menu:** Hệ thống, Định tuyến. Trạng thái: Trạng thái, Gateways.

- WAN thứ hai tự thay khi đường chính mất cáp hoặc mất Internet. Mỗi gateway có địa chỉ theo dõi, hiện độ trễ và tỉ lệ mất gói.
- **Gateway mặc định:** tự động (WAN đầu tiên còn chạy, có lại thì quay về), một nhóm, hoặc chỉ một WAN.
- **Nhóm gateway:** bậc (tier) và trọng số. Bậc thấp dùng trước; cùng bậc thì chia tải.
- **Giữ kết nối:** mỗi máy đi cố định một WAN khi chia tải.
- **Theo quy tắc:** quy tắc tường lửa chọn gateway, có thể bắt buộc chỉ đi đường đó.
- **Route tĩnh** tới các mạng sau router khác.
- Nhiều kết nối PPPoE, mỗi đường quay số riêng.
- Mở cổng, trang quản trị và VPN trả lời được trên mọi WAN.
- Cần OSPF hoặc BGP thì cài plugin.

- **Số ping là đến đâu?** Cạnh số mili giây ghi đích, ví dụ "đến DNS Google"; nút **i** liệt kê các địa chỉ được ping và chỗ đổi. Số đó chỉ đúng với các máy chủ ấy.
- **Ping bao nhiêu:** có **từ 2 WAN** thì mỗi địa chỉ 1 gói mỗi giây, để chuyển đường nhanh. **Chỉ 1 WAN** thì 5 giây một gói, vì không có đường nào khác để chuyển sang (từ bản 0.22.5). Mỗi WAN hỏi 2 địa chỉ, thêm 2 nếu có IPv6. Đó là ping (ICMP) rất nhỏ, không phải truy vấn DNS. Không có trả lời nào trong **6 giây** (máy một WAN: **30 giây**) thì coi là đứt; trả lời ổn định **5 giây** mới dùng lại. Đường tính tiền theo dung lượng hoặc nhà mạng chặn ping: chọn **Không theo dõi** ở tab Gateway; PPPoE quay số khi cần thì vốn không ping.
- **Có 2 WAN và lo DNS công cộng chặn ping?** Ở tab **Gateway**, đặt **IP theo dõi** là địa chỉ bạn tin tưởng, ví dụ máy chủ của công ty ở ngoài Internet. Nên điền **ít nhất 2 địa chỉ**, vì chỉ một mà máy đó tắt thì mọi WAN đều bị coi là đứt. Địa chỉ phải trả lời ping, đi tới được qua từng WAN, và nằm ngoài mạng nhà cung cấp (đừng dùng router của họ: Internet phía sau đứt mà nó vẫn trả lời).
