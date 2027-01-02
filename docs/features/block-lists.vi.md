# Chặn theo danh sách

[Mọi tính năng](../FEATURES.vi.md) · [English](block-lists.md)

**Menu:** Tường lửa, Chặn theo danh sách. Tắt cho đến khi bạn bật. Tương tự pfBlockerNG.

- **Danh sách IP:** tường lửa từ chối kết nối với các địa chỉ trong danh sách, chiều vào, ra hoặc cả hai.
- **Danh sách tên miền:** tên trong danh sách (quảng cáo, theo dõi, mã độc, trang giả, người lớn, cờ bạc) coi như không tồn tại.
- **Nguồn:** danh sách có sẵn, bấm một nút là thêm: StevenBlack, OISD, AdGuard, HaGeZi, FireHOL, Spamhaus DROP, Emerging Threats...; hoặc thêm danh sách riêng bằng địa chỉ web. Tự tải lại theo giờ; tải lỗi thì giữ bản tốt trước đó.
- **Quốc gia** (từ bản 0.22.7): thẻ IP, mục **Quốc gia**, bấm **Thêm quốc gia**. Sau đó mỗi nước một dòng, chọn riêng: Chặn vào (họ không vào được bạn, bạn vẫn vào được họ), Chặn ra, Chặn cả 2, Không chặn; có ô Chỉ ghi log (không chặn, chỉ ghi lại, để thử trước). Mỗi quốc gia thành một danh sách IPv4 và một IPv6 lấy từ ipdeny.com, tự cập nhật như danh sách khác; không cần key. Tính theo nơi đăng ký địa chỉ, và VPN vượt qua được. Chỉ chặn các quốc gia đã tick; không có kiểu "chỉ cho phép các nước này".
- **Chỉ theo dõi** để thử danh sách; mục luôn cho phép và luôn chặn của riêng bạn.
- **Báo cáo:** kết nối và tên bị chặn, theo danh sách, địa chỉ, tên và máy; quốc gia khi có key MaxMind miễn phí. Một nút trong cảnh báo để cho qua.
- Có thể hiện trang cho biết danh sách nào chặn (chỉ http thường).
- Có thể trả lời thay máy chủ DNS khác, và chặn DNS over TLS từ bên trong. DNS over HTTPS không chặn được.
- Đây không phải phần mềm diệt virus.
