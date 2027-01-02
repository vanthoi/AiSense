# AiSense làm sẵn phần khó

[Mọi tính năng](../FEATURES.vi.md) · [English](automatic.md)

## Vì sao cấu hình ít mà vẫn an toàn
Với AiSense, bạn chỉ cần **bật chức năng mình cần** (DHCP, mở cổng, thêm thiết bị VPN). Quy tắc tường lửa, NAT và cài đặt dịch vụ đi kèm được tạo theo **quy tắc cố định** của chương trình, **hiện đầy đủ để bạn xem**, và tự gỡ khi bạn tắt chức năng.

- **Quy tắc cố định trong mã, không phải AI quyết định.** Cùng một cấu hình luôn sinh ra đúng một bộ quy tắc nftables. Không có AI nào chạy trong tường lửa; không nhập API key thì mọi thứ vẫn hoạt động đầy đủ.
- **Mặc định là chặn.** Kết nối vào tường lửa và đi xuyên qua đều bị chặn nếu không có gì cho phép. Bản cài mới chỉ có một quy tắc: LAN được đi ra mọi nơi. Interface thêm sau chưa có quy tắc nào nên chưa đi đâu được.
- **Chỉ mở đúng phần chức năng cần**, đúng interface, đúng cổng; tắt chức năng thì phần đã mở biến mất theo.
- **Không có cửa ngầm.** Trang **Rules** và **NAT** hiện mọi thứ AiSense tự mở, chặn, chuyển hướng, kèm chức năng tạo ra. Danh sách này đọc từ chính bộ quy tắc đang chạy, không phải từ cài đặt.
- **AI chỉ là trợ lý tùy chọn:** nó soạn đề xuất, bạn xem và tự bấm Áp dụng.

|Bạn muốn tự kiểm tra|Xem ở đâu|
|---|---|
|Toàn bộ quy tắc đang chạy thật|Chẩn đoán › Bảng mạng › Quy tắc đang chạy|
|Riêng phần AiSense tự thêm|Tường lửa › Rules, NAT (phần quy tắc tự động)|
|Có ai sửa quy tắc từ ngoài không|Chẩn đoán › Kiểm tra quy tắc|
|Chương trình làm gì bên trong|[Mã nguồn công khai](https://github.com/vanthoi/AiSense)|

> **Lưu ý:** Mã nguồn được viết với sự trợ giúp của AI và chưa được bên độc lập nào kiểm định. Vì vậy mã và bộ quy tắc được để mở cho bạn tự kiểm tra.

## Những quy tắc và NAT được tạo tự động

|Bạn làm|AiSense tự làm|
|---|---|
|Cài đặt|Chặn mặc định; chặn nguồn private và bogon trên WAN; NAT ra ngoài cho các máy trong LAN|
|Có interface quản trị hoặc LAN|Quy tắc chống tự khóa cho SSH và trang web ở interface quản trị; trang quản trị trên WAN đóng|
|Bật DHCP trên một LAN|Mở cổng DHCP; cho máy trong LAN hỏi DNS (khi DNS cấp cho máy để trống)|
|WAN nhận địa chỉ bằng DHCP|Nhận trả lời DHCP, DHCPv6 của nhà mạng|
|Bật máy chủ giờ cho LAN|Mở cổng giờ (UDP 123) cho LAN|
|Thêm port forward|Quy tắc cho qua đúng máy và cổng đích; nếu tick NAT reflection thì thêm quy tắc cho máy trong LAN|
|Bật WireGuard, OpenVPN, IPsec|Mở cổng VPN, đường đi cho thiết bị VPN, NAT khi cần, khóa và chứng chỉ|
|Bật HA, SNMP, UPnP, IGMP, captive portal|Mở đúng cổng và giao thức của chức năng đó ở đúng mạng|
|Dùng IPv6|Cho các gói ICMPv6 bắt buộc phải có (nếu chặn thì IPv6 không chạy)|
|Dùng PPPoE hoặc VPN|Chỉnh MSS để trang web không bị treo vì gói quá cỡ|
|Tắt một interface|Cắt mọi lưu lượng qua cổng đó, cả kết nối đang mở|

- Quy tắc chặn của bạn vẫn được xét trước các quy tắc mở sẵn cho DNS và giờ.
- Trả lời của kết nối đã được cho phép thì tự đi qua: không cần viết quy tắc chiều về.
- Gói hỏng (invalid) bị chặn.

> **Lưu ý:** Thêm quy tắc chặn mới không cắt các kết nối đã mở từ trước; chúng kết thúc khi đóng. Riêng quy tắc theo lịch khi đến giờ chặn thì cắt luôn.

## Những lớp bảo vệ bật sẵn
Không cần cấu hình gì, chống tấn công đã chạy trên WAN với các mức mặc định, chỉnh được ở Tường lửa › Chống tấn công.

|Dấu hiệu|Mức mặc định|Xử lý|
|---|---|---|
|Thử nhiều cổng đóng|quá 10 cổng mỗi phút|Khóa 60 phút|
|Mở nhiều kết nối SSH|quá 6 lần mỗi phút từ WAN|Khóa 60 phút|
|Kẻ quay lại|lần 2, 3, từ lần 4|Khóa 6 giờ, 24 giờ, 7 ngày|
|Máy trong LAN dò mật khẩu|sai 5 lần|Cấm SSH và trang quản trị 15 phút, Internet vẫn dùng được|
|Cổng đã mở ra ngoài|300 kết nối mới/phút và 200 kết nối đang mở mỗi địa chỉ; 300 kết nối mới/giây tổng cộng|Chặn phần vượt|
|Dội ping|quá 10 gói mỗi giây|Chặn phần vượt|

- Với IPv6, kẻ tấn công bên ngoài bị tính theo cả dải /64.
- Chỉ xét kết nối do phía ngoài mở, nên kẻ giả địa chỉ (ví dụ giả máy chủ DNS) không lừa được tường lửa khóa nhầm.
- Quy tắc nạp lại thì địa chỉ đang bị khóa vẫn bị khóa.

## Địa chỉ bị cấm: chặn ngay ở cửa, chừa chỗ cho người dùng thật
Danh sách cấm đứng **đầu tiên**, trước port forward và trước mọi quy tắc của bạn. Đã bị cấm thì gói bị chặn ngay, không tốn thêm bước xét quy tắc, đếm giới hạn hay theo dõi nào.

- Gói đến từ địa chỉ bị cấm → **chặn ngay**, kể cả thuộc kết nối họ đã mở trước đó.
- Quy tắc Cho phép hay port forward của bạn **không** làm địa chỉ đang bị cấm lọt vào.
- Chỉ xét chiều do phía ngoài mở: trả lời cho kết nối do mạng của bạn mở không bị chặn.
- Cấm theo mức: lần đầu 60 phút, quay lại thì 6 giờ, 24 giờ, rồi 7 ngày; hết hạn tự mở, không phải dọn tay. Đổi các mức này ở Tường lửa › Chống tấn công.
- Địa chỉ trong mục **Không bao giờ khóa** được bỏ qua.
- Danh sách cấm dùng chung cho mọi WAN: đường truyền chuyển sang WAN dự phòng thì vẫn cấm như cũ.

## Internet hỏng một đường thì tự chuyển

- AiSense không chỉ nhìn dây cắm: nó **ping liên tục** địa chỉ theo dõi qua từng WAN (mặc định 1.1.1.1, 8.8.8.8 và IPv6 tương ứng). Còn dây, còn IP mà không ra Internet vẫn bị phát hiện.
- Mặc định sau 6 giây không trả lời thì coi là hỏng; đặt thêm được ngưỡng mất gói và độ trễ để bỏ đường quá tệ.
- Đường hỏng có lại thì tự quay về; đường phải tốt rõ ràng mới được dùng lại, để không nhảy qua lại liên tục.
- Nếu mọi đường đều không trả lời, AiSense không tắt hết mà vẫn giữ một đường, vì có thể chỉ địa chỉ theo dõi bị lỗi.
- Kết nối mới đi đường mới ngay; ứng dụng đang kết nối qua đường hỏng có thể phải kết nối lại.

> **Lưu ý:** Cần ít nhất hai WAN. Thử trước bằng cách rút dây WAN chính khi đang rảnh.

## Lưới an toàn khi bạn cấu hình sai hoặc có sự cố

- **Kiểm tra trước khi nạp:** cấu hình sai bị từ chối; dải mạng trùng cổng khác, hoặc địa chỉ đang có thiết bị khác giữ, không được nhận.
- **Nạp nguyên khối:** bộ quy tắc vào kernel một lần, rồi được đọc lại để chắc không thiếu, không thừa quy tắc.
- **Không xác nhận thì quay về** (60 giây, 180 giây khi đổi địa chỉ hoặc PPPoE).
- **Khởi động:** quy tắc được nạp trước khi mạng bật. Không nạp được bộ quy tắc nào thì WAN bị giữ tắt, chỉ quản trị được từ bên trong.
- Quy tắc bị sửa từ ngoài thì khôi phục và báo (từ bản 0.22.5 gần như ngay, kèm chương trình đã sửa); quy tắc đang chạy và tệp dùng lúc khởi động còn được so lại **mỗi phút**.
- **Cập nhật lỗi** (AiSense hoặc Ubuntu) thì quay về bản cũ.
- **Cấu hình hỏng do mất điện** được khôi phục từ bản sao lúc khởi động.
- **Ổ đĩa đầy từ 90%** thì tự dọn nhật ký cũ và gói đã tải, không đụng cấu hình và bản sao lưu.
- **Mật khẩu, khóa** được mã hóa trên đĩa; trang web chạy bằng người dùng không có quyền root.

> **Lưu ý:** **Giới hạn cần biết.** (1) Hoàn tác không cắt kết nối đã mở trong lúc thử: một quy tắc lỡ mở quá rộng thì kết nối đã vào theo nó vẫn còn cho tới khi tự đóng; muốn cắt ngay thì khởi động lại máy. (2) Nếu có ai xóa cả bảng quy tắc, AiSense nạp lại quy tắc nhưng các lệnh cấm tạm lúc đó bị mất; địa chỉ tấn công lại sẽ bị cấm lại. (3) Người có quyền root trên máy vẫn tắt được AiSense: hãy giữ kỹ mật khẩu, khóa SSH và quyền sudo.
