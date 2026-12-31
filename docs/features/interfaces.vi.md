# Card mạng và interface

[Mọi tính năng](../FEATURES.vi.md) · [English](interfaces.md)

**Menu:** Interfaces, Assignments; sau đó mỗi interface một trang.

## Gán card
- Chọn card nào là WAN, LAN..., đổi chéo hai card, thêm hoặc bỏ interface. Không xác nhận sau khi bấm Áp dụng thì tự quay lại.
- Card được nhận theo địa chỉ MAC, đổi khe cắm không làm lẫn WAN và LAN. Cần ít nhất 2 card.
- Interface quản trị (tùy chọn) luôn giữ SSH và trang web, không dùng làm đường ra Internet.

- Cổng giữ nguyên tên của máy (enp1s0…); WAN, LAN là tên gọi đặt lên trên. VLAN mới đặt tên card.số, như pfSense.
- Cổng đã tắt không hiện trên menu và danh sách chọn; bật lại ở mục Gán card.
- Trạng thái cổng hiện nhiệt độ và mức tín hiệu quang của module SFP.

## Kiểu kết nối
- WAN: DHCP, địa chỉ tĩnh hoặc PPPoE. LAN: địa chỉ tĩnh.
- Mỗi interface: bật/tắt, địa chỉ MAC (cho nhà mạng chỉ nhận thiết bị đã đăng ký), MTU, MSS, chặn nguồn private và bogon.
- PPPoE dùng MTU 1492; chạy được 1500 khi nhà mạng hỗ trợ RFC 4638. Rớt thì tự quay số lại.

## Cổng ghép từ card
Các thẻ trên trang gán card:
- **Nhóm interface:** một quy tắc cho nhiều interface.
- **Wireless:** xem [Wi-Fi](wifi.vi.md).
- **VLANs:** mạng gắn thẻ, có ưu tiên 802.1p.
- **PPPs:** PPPoE trên card hoặc VLAN.
- **Bridges:** gộp nhiều card thành một LAN.
- **LAGGs:** nhiều dây tới một switch thành một đường: dự phòng, LACP (gộp băng thông) hoặc chia tải.
- **GREs / GIFs:** đường hầm tới router khác. Không mã hóa.

## Chọn kiểu cổng cho hợp lý

|Nối vào cổng|Kiểu nên chọn|DHCP Server|Quy tắc|
|---|---|---|---|
|Đường Internet|WAN|Không|Không cần thêm|
|Máy người dùng, Wi-Fi nội bộ|LAN hoặc VLAN|Bật|Cho đi những nơi cần|
|Khách, camera, thiết bị không tin|LAN hoặc VLAN riêng|Bật|Chỉ cho ra Internet, chặn sang mạng khác|
|Module SFP, modem nhà mạng (chỉ để xem trang của nó)|LAN, IP tĩnh cùng dải với thiết bị|**Không**|**Không thêm**|
|Máy riêng của người quản trị|Quản lý|Tùy|Thiết bị ở đây được đăng nhập vào tường lửa và không bị tự cấm khi dò cổng|
- Cổng LAN mới chưa có quy tắc thì tab của nó ghi "Chưa có quy tắc: mọi kết nối mới từ interface này bị chặn". Với module SFP hay modem, để nguyên như vậy là đúng. Dòng tự động **icmpv6** vẫn có vì IPv6 cần nó.
- Thêm xong, Áp dụng, thử Internet rồi mới bấm **Giữ cấu hình**, nhất là khi cổng đó còn chở VLAN của WAN.

## Cổng nối module SFP, modem nhà mạng

- Số liệu in/out của cổng đếm **mọi khung dữ liệu**, gồm cả WAN VLAN chạy trên cổng đó và cả gói sẽ bị chặn. Số vẫn nhảy không có nghĩa là thiết bị đang gửi ra Internet.
- Quy tắc tường lửa không quản được thứ module tự gửi về phía đường quang của nhà mạng, vì gói đó không đi qua tường lửa.
