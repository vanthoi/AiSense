# Luật tường lửa, alias và lịch

[Mọi tính năng](../FEATURES.vi.md) · [English](firewall-rules.md)

**Menu:** Tường lửa: Rules, Alias, Lịch.

## Luật
- Mỗi interface một thẻ, xét từ trên xuống; luật khớp đầu tiên quyết định. Không luật nào cho phép thì bị chặn.
- **Luật nổi** áp cho nhiều interface và được xét trước.
- Hành động: cho phép, chặn (im lặng) hoặc từ chối (trả lời ngay). Chiều vào hoặc ra.
- IPv4, IPv6 hoặc cả hai; TCP, UDP, ICMP hoặc mọi giao thức; nguồn và đích là địa chỉ, mạng hoặc alias; cổng.
- Chọn gateway, lịch, ghi chú, bật/tắt, ghi nhật ký cho từng luật.

- Nguồn và đích chọn được "tất cả trừ".
- Giới hạn số kết nối: tổng, mỗi địa chỉ, và số mới mỗi phút (luật và port forward).
- **Không có cửa ngầm:** trang Rules và NAT hiện cả những gì AiSense tự mở, chặn và chuyển hướng (chỉ xem), mỗi dòng ghi rõ chức năng nào tạo ra.

## Alias
Đặt tên cho một nhóm địa chỉ, mạng, tên miền hoặc cổng. Sửa alias thì mọi luật dùng nó đổi theo. Tên miền được tra lại sau vài phút.

## Lịch
Ngày trong tuần và giờ, kể cả qua nửa đêm. Luật chỉ tính trong giờ đó.

## Đổi cấu hình an toàn
Lưu đưa thay đổi vào bản nháp. **Áp dụng** cho chạy thử; không bấm **Giữ cấu hình này** kịp thời (60 giây, 180 giây khi đổi địa chỉ) thì cấu hình cũ quay lại. Khởi động lại máy cũng quay lại.

## Nâng cao
Hệ thống, Cài đặt chung, Nâng cao: số kết nối tối đa, thời gian giữ kết nối, lọc route tĩnh, TFTP proxy, Don't-Fragment, IP ID ngẫu nhiên, offload của card.

## Luật của bạn so với luật tự sinh

Bạn không sửa được luật tự sinh, nhưng luật **chặn** của bạn thường đứng trước nó. Luật xét từ trên xuống, trúng cái đầu tiên là dừng.

|Muốn chặn|Được không|Cách làm|
|---|---|---|
|LAN sang VLAN hay LAN khác|Được|Ở tab LAN, thêm luật Chặn tới mạng kia, đặt **trên** luật cho đi mọi nơi|
|Một máy sang một máy ở **mạng khác**|Được|Như trên, nguồn và đích là địa chỉ hai máy|
|Máy trong mạng dùng DNS hay giờ của tường lửa|Được|Luật Chặn ở interface đó|
|Người dùng VPN, hoặc máy trong mạng đi vào cổng đã mở (NAT reflection)|Được, bằng **Floating**|Luật ở tab interface không thắng được phần cho qua tự sinh này|
|Máy trong LAN vào trang quản trị, SSH|Được|Luật ở tab LAN không thắng được luật chống tự khóa. Dùng **Máy bị chặn** (DHCP Server), hoặc từ bản 0.22.5 danh sách **Chỉ các địa chỉ này được quản trị** (Cài đặt chung)|
|Hai máy **cùng một mạng** thấy nhau|Không|Chúng nói chuyện qua switch hoặc Wi-Fi, không qua tường lửa. Tách VLAN, hoặc bật cách ly cổng trên switch, cách ly máy khách trên AP|

> Bình thường luật chặn mới **không cắt kết nối đã mở**. Từ bản 0.22.6, đánh dấu **Cắt kết nối đang mở** trên luật Chặn hoặc Từ chối thì chúng bị cắt ngay khi áp dụng (đúng nguồn, đích, giao thức, cổng của luật). Dùng khi một máy bị chiếm quyền. Kết nối tới chính tường lửa không bị cắt; không xác định được rõ (ví dụ nguồn là địa chỉ MAC) thì không cắt gì và ghi vào nhật ký. Nếu một luật cho phép đứng trước vẫn cho kết nối đó, máy sẽ nối lại được.

- **Luật không bao giờ khớp** (từ bản 0.22.6): khi một luật đứng trước đã bắt hết những gì luật sau bắt, danh sách ghi ngay dưới luật sau: "Không bao giờ khớp" (hành động khác nhau) hoặc "Thừa" (cùng hành động). Chỉ báo khi chắc chắn từ **một** luật; nhiều luật gộp lại mới che kín, hoặc hai alias chứa nhau, thì không báo.

- **Nguồn theo địa chỉ MAC** (từ bản 0.22.5): trong ô Nguồn, chọn máy ở nhóm "Máy theo địa chỉ MAC" hoặc gõ MAC (nhiều MAC cách nhau dấu phẩy). Máy đổi IP vẫn bị luật bắt. Ví dụ chặn một máy sang VLAN kế toán mà vẫn ra Internet. Chỉ đúng với máy nối thẳng vào LAN hoặc VLAN của tường lửa: sau router hay switch L3 thì tường lửa chỉ thấy MAC của thiết bị đó; MAC cũng giả được. Muốn chặn hẳn một máy cho nhanh thì dùng nút **Chặn** ở Trạng thái › DHCP leases.
