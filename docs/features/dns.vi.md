# DNS và DNS động

[Mọi tính năng](../FEATURES.vi.md) · [English](dns.md)

**Menu:** Dịch vụ: DNS Forwarder, DNS Resolver, Dynamic DNS.

- **Forwarder:** chuyển câu hỏi tới máy chủ bạn chọn, có nút thử xem chúng trả lời không.
- **Mã hóa DNS** (DNS over TLS): nhà mạng không đọc, không sửa được tên các trang bạn hỏi.
  - Không bật sẵn; đường mạng hỗ trợ thì trang web gợi ý bật, có nút giải thích.
  - Máy chủ không trả lời qua mã hóa thì có cảnh báo trên trang và qua kênh thông báo.
  - Lỗi liên tục 1 phút mà DNS thường vẫn được thì tạm dùng DNS thường, tự bật lại sau ít nhất 5 phút. Có ô **Không bao giờ hỏi không mã hóa** cho ai cần chặt chẽ.
- **Resolver:** tự phân giải từ máy chủ gốc (unbound) với DNSSEC. Chỉ bật một trong hai.
- Tên miền LAN, tên máy riêng, chuyển tiếp theo tên miền, chống rebinding.
- Không ghi truy vấn DNS vào nhật ký trừ khi bạn bật.
- Để đỡ hao SSD, nhật ký DNS và DHCP nằm trong RAM, ghi xuống đĩa mỗi giờ và khi tắt máy.
- **Dynamic DNS** giữ tên miền trỏ đúng địa chỉ của bạn: Cloudflare, No-IP, DuckDNS, Dynu, DynDNS và dịch vụ khác qua địa chỉ cập nhật, theo từng WAN.
  Giữ được tên IPv4 (A) hoặc IPv6 (AAAA); tên IPv6 trỏ được vào tường lửa hoặc một máy chủ trong LAN, tự đổi theo dải của nhà mạng. Có thay đổi thì gửi đi trong vài giây. Có link mở đúng trang của nhà cung cấp để lấy khóa.
