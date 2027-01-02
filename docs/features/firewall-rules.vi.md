# Quy tắc tường lửa, alias và lịch

[Mọi tính năng](../FEATURES.vi.md) · [English](firewall-rules.md)

**Menu:** Tường lửa: Quy tắc, Alias, Lịch.

## Quy tắc
- Mỗi interface một thẻ, xét từ trên xuống; quy tắc khớp đầu tiên quyết định. Không quy tắc nào cho phép thì bị chặn.
- **Quy tắc nổi** áp cho nhiều interface và được xét trước.
- Hành động: cho phép, chặn (im lặng) hoặc từ chối (trả lời ngay). Chiều vào hoặc ra.
- IPv4, IPv6 hoặc cả hai; TCP, UDP, ICMP hoặc mọi giao thức; nguồn và đích là địa chỉ, mạng hoặc alias; cổng.
- Chọn gateway, lịch, ghi chú, bật/tắt, ghi nhật ký cho từng quy tắc.

- Nguồn và đích chọn được "tất cả trừ".
- Giới hạn số kết nối: tổng, mỗi địa chỉ, và số mới mỗi phút (quy tắc và port forward).
- **Không có cửa ngầm:** trang Rules và NAT hiện cả những gì AiSense tự mở, chặn và chuyển hướng (chỉ xem), mỗi dòng ghi rõ chức năng nào tạo ra.

## Alias
Đặt tên cho một nhóm địa chỉ, mạng, tên miền hoặc cổng. Sửa alias thì mọi quy tắc dùng nó đổi theo. Tên miền được tra lại sau vài phút.

## Lịch
Ngày trong tuần và giờ, kể cả qua nửa đêm. Quy tắc chỉ tính trong giờ đó.

## Đổi cấu hình an toàn
Lưu đưa thay đổi vào bản nháp. **Áp dụng** cho chạy thử; không bấm **Giữ cấu hình này** kịp thời (60 giây, 180 giây khi đổi địa chỉ) thì cấu hình cũ quay lại. Khởi động lại máy cũng quay lại.

## Nâng cao
Hệ thống, Cài đặt chung, Nâng cao: số kết nối tối đa, thời gian giữ kết nối, lọc route tĩnh, TFTP proxy, IP ID ngẫu nhiên, offload của card.

## Quy tắc của bạn so với quy tắc tự sinh

Bạn không sửa được quy tắc tự sinh, nhưng quy tắc **chặn** của bạn thường đứng trước nó. Quy tắc xét từ trên xuống, trúng cái đầu tiên là dừng.

|Muốn chặn|Được không|Cách làm|
|---|---|---|
|LAN sang VLAN hay LAN khác|Được|Ở tab LAN, thêm quy tắc Chặn tới mạng kia, đặt **trên** quy tắc cho đi mọi nơi|
|Một máy sang một máy ở **mạng khác**|Được|Như trên, nguồn và đích là địa chỉ hai máy|
|Máy trong mạng dùng DNS hay giờ của tường lửa|Được|Quy tắc Chặn ở interface đó|
|Người dùng VPN, hoặc máy trong mạng đi vào cổng đã mở (NAT reflection)|Được, bằng **Floating**|Quy tắc ở tab interface không thắng được phần cho qua tự sinh này|
|Máy trong LAN vào trang quản trị, SSH|Được|Quy tắc ở tab LAN không thắng được quy tắc chống tự khóa. Dùng **Máy bị chặn** (DHCP Server), hoặc từ bản 0.22.5 danh sách **Chỉ các địa chỉ này được quản trị** (Cài đặt chung)|
|Hai máy **cùng một mạng** thấy nhau|Không|Chúng nói chuyện qua switch hoặc Wi-Fi, không qua tường lửa. Tách VLAN, hoặc bật cách ly cổng trên switch, cách ly máy khách trên AP|

> Từ bản 0.22.8, xóa, tắt hay thu hẹp quy tắc cho phép hoặc chuyển tiếp cổng, hoặc thu quyền VPN, thì kết nối đang dùng quyền đó bị cắt; quy tắc mới được tích sẵn **Cắt kết nối đang mở**. Không tích thì quy tắc chặn mới **không cắt kết nối đã mở**. Từ bản 0.22.6, đánh dấu **Cắt kết nối đang mở** trên quy tắc Chặn hoặc Từ chối thì chúng bị cắt ngay khi áp dụng (đúng nguồn, đích, giao thức, cổng của quy tắc). Dùng khi một máy bị chiếm quyền. Kết nối tới chính tường lửa không bị cắt; không xác định được rõ (ví dụ nguồn là địa chỉ MAC) thì không cắt gì và ghi vào nhật ký. Nếu một quy tắc cho phép đứng trước vẫn cho kết nối đó, máy sẽ nối lại được.

- **Quy tắc không bao giờ khớp** (từ bản 0.22.6): khi một quy tắc đứng trước đã bắt hết những gì quy tắc sau bắt, danh sách ghi ngay dưới quy tắc sau: "Không bao giờ khớp" (hành động khác nhau) hoặc "Thừa" (cùng hành động). Chỉ báo khi chắc chắn từ **một** quy tắc; nhiều quy tắc gộp lại mới che kín, hoặc hai alias chứa nhau, thì không báo.

- **Nguồn theo địa chỉ MAC** (từ bản 0.22.5): trong ô Nguồn, chọn máy ở nhóm "Máy theo địa chỉ MAC" hoặc gõ MAC (nhiều MAC cách nhau dấu phẩy). Máy đổi IP vẫn bị quy tắc bắt. Ví dụ chặn một máy sang VLAN kế toán mà vẫn ra Internet. Chỉ đúng với máy nối thẳng vào LAN hoặc VLAN của tường lửa: sau router hay switch L3 thì tường lửa chỉ thấy MAC của thiết bị đó; MAC cũng giả được. Muốn chặn hẳn một máy cho nhanh thì dùng nút **Chặn** ở Trạng thái › DHCP leases.

## Giới hạn thiết bị

**Menu:** Tường lửa, Giới hạn thiết bị (từ bản 0.22.7). Dành cho camera, đầu ghi, máy kế toán...: chỉ ra được những nơi bạn liệt kê, dù quy tắc cho phép gì ("zero trust egress").

- Chọn thiết bị theo MAC (gồm cả IPv4 và IPv6), địa chỉ IP hoặc dải mạng. Chỉ nhập IPv4 thì IPv6 của thiết bị đó không bị xét.
- Nơi được phép: tên miền (gồm tên miền con), địa chỉ, dải mạng; có thể chỉ một số cổng. Để trống: không ra Internet. Mạng nội bộ, kể cả đầu kia của đường VPN, không bị ảnh hưởng.
- Nên **Chỉ ghi log** trước: những gì lẽ ra bị chặn hiện trong log tường lửa, qua đó biết thiết bị cần nơi nào.
- Tên miền chỉ có tác dụng khi thiết bị dùng AiSense làm DNS: AiSense ghi lại địa chỉ nó trả lời. Trang lớn dùng chung địa chỉ, nên cho một tên có thể lọt cả tên khác cùng địa chỉ.
- Chỉ xét kết nối mới; kết nối đang mở lúc bấm Áp dụng chạy tiếp đến khi tự đóng. Thiết bị vẫn hỏi AiSense được mọi tên miền, nên không chặn được dữ liệu giấu trong câu hỏi DNS.
- Chỉ giới hạn những gì thiết bị **tự mở ra**. Mở cổng NAT hoặc UPnP vẫn cho bên ngoài kết nối **vào** thiết bị: kiểm tra NAT và đừng cho thiết bị đó dùng UPnP.
- Thiết bị còn nhớ câu trả lời DNS cũ: vừa cho phép một tên miền thì chờ vài phút hoặc khởi động lại thiết bị.

## Máy khách

- **Thiết bị lạ:** khi bật theo dõi, máy chưa từng thấy được ghi là mới và được báo. Máy đã thấy đến lúc đó coi là nội bộ.
- Chọn **Nội bộ**, **Máy khách** hoặc **Chặn**; "Tự chuyển máy mới vào Máy khách" là công tắc riêng, mặc định tắt.
- **Máy khách:** dùng Internet hay không, mạng và địa chỉ nội bộ được vào, cổng Internet, giới hạn tốc độ, giờ dùng (theo Lịch), tự quên sau số ngày vắng. Không bao giờ vào trang quản trị hay SSH.
- **Giới hạn:** máy chung switch hay Wi-Fi vẫn thấy nhau; máy giả địa chỉ của máy nội bộ thì không phát hiện được.
- **Mạng khách:** nút trên trang Máy khách. Tạo mới là một VLAN (hoặc card rảnh) kèm địa chỉ, DHCP và quy tắc tự sinh, thu hồi khi chọn Không. Với mạng có sẵn chỉ áp giới hạn khách, quy tắc cho phép bạn tự tạo. Quy tắc của bạn không gỡ được giới hạn khách. Switch hoặc Wi-Fi phải dùng đúng số VLAN.
