# Đồng bộ giữa các nơi (hai văn phòng)

[README](../README.vi.md) · [English](SITESYNC.md)
**Menu:** Hệ thống, Đồng bộ giữa các nơi

Dùng khi muốn tường lửa ở VP2 giống VP1 ở **một số hạng mục**, còn WAN, VPN, định tuyến mỗi nơi giữ riêng. VP1 là **nguồn**, VP2 **lấy về**. Không có gì chảy ngược về nguồn. Một nguồn phục vụ được nhiều nơi. Hai máy đặt cạnh nhau để dự phòng thì dùng **Dự phòng hai máy (HA)**.

## Thiết lập
1. Nối hai nơi bằng [đường hầm Site-to-site](features/wireguard.vi.md) (nên dùng). Không có đường hầm thì phải tự thêm quy tắc ở WAN của máy nguồn cho cổng **3782**, chỉ từ địa chỉ của VP2.
2. Trên VP2, mở trang này, chép **Mã của máy này**.
3. Trên VP1: **Máy này** = **Là nguồn**, thêm một dòng ở **Những nơi được lấy**: `vp2 = mã-vừa-chép`. Áp dụng. Chép **Mã của máy này** của VP1.
4. Trên VP2: **Máy này** = **Lấy từ một nguồn**, nhập địa chỉ và mã của VP1, chọn cách lấy cho từng hạng mục. Áp dụng.
5. Muốn quy tắc nào dùng chung: trên VP1 sửa quy tắc đó, tick **Cho nơi khác**.

## Mỗi hạng mục chọn một trong ba
|Chọn|Máy 2 làm gì|
|---|---|
|**Không lấy**|Giữ nguyên của mình|
|**Duyệt rồi mới lấy**|Hiện danh sách sẽ thêm, sửa, xóa. Bỏ tick mục không muốn, bấm **Đưa vào bản nháp**, xem lại rồi **Áp dụng**|
|**Tự động**|Tự lấy và áp dụng, mỗi phút kiểm tra một lần|
- Chỗ **cả hai bên cùng sửa** một mục thì dù chọn tự động vẫn dừng lại **hỏi bạn**.
- Trước khi thay đổi, máy 2 lưu một bản cấu hình vào lịch sử.
- Tài khoản không qua bản nháp: khi bạn đồng ý (hoặc tự động) là có hiệu lực ngay.

## Hạng mục chép được
|Hạng mục|Ghi chú|
|---|---|
|Quy tắc đánh dấu "Cho nơi khác"|Nằm **trên** quy tắc riêng của máy 2. Alias và lịch mà quy tắc dùng được gửi kèm|
|Alias, Lịch, Tên DNS, Chặn danh sách|Từng mục một|
|Người dùng và máy chủ xác thực|Tài khoản admin chính của máy 2 không bị đụng|
|Mở cổng, NAT ra, Băng thông|Địa chỉ đích được đổi sang dải mạng của máy 2. NAT 1:1 không chép|
|DHCP server|Dải cấp và IP cố định được đổi sang dải của máy 2: nguồn cấp `192.168.5.100–200`, máy 2 ở `192.168.7.x` thì nhận `192.168.7.100–200`|
|Địa chỉ LAN và VLAN|Máy 2 lấy đúng địa chỉ của nguồn|
**Mạng nào ứng với mạng nào:** sau lần lấy đầu tiên, trang hiện bảng các mạng của máy nguồn. Mạng trùng tên được chọn sẵn (LAN chính ứng với LAN chính); mạng còn lại bạn chọn mạng ở đây, hoặc **Không lấy**. Chưa chọn thì quy tắc, DHCP và địa chỉ của mạng đó không chép, và được nêu ở "Bỏ qua". Lựa chọn có hiệu lực sau khi Áp dụng. Khi địa chỉ LAN đổi, DHCP đang cấp trên cổng đó chuyển theo. Nguồn là cặp HA thì gửi địa chỉ dùng chung.

**Quy tắc trùng:** nếu ở đây đã tự tạo một quy tắc (hoặc mở cổng) giống hệt, hay cùng đối tượng nhưng quyết định khác với mục của nguồn, bạn được hỏi: giữ mục ở đây, hay dùng mục của nguồn thay vào đúng chỗ đó. Hạng mục để **Tự động** cũng vẫn hỏi. Nút **Gộp** của HA cũng hỏi như vậy.

> Địa chỉ IP ghi thẳng trong quy tắc và alias được chép **nguyên văn**, không đổi sang dải của máy 2 (vì có thể bạn muốn trỏ về máy ở VP1). Muốn quy tắc chạy đúng ở cả hai nơi thì dùng "mạng LAN", "IP của cổng" thay cho số.

> **Địa chỉ LAN**: hai nơi nối VPN mà trùng dải thì không thấy nhau, nên chương trình bỏ qua mục này nếu nguồn hoặc đường hầm đang dùng dải đó. Khi địa chỉ LAN đổi, bạn phải mở lại trang quản trị theo địa chỉ mới. Nên để **Duyệt**, không để tự động.

- Không chép: WAN, PPPoE, VPN và khóa VPN, định tuyến và gateway, Dynamic DNS, tên máy, cài đặt quản trị.

## Mục của riêng máy 2
- Mục tạo trên máy 2 **vẫn giữ**. Mục của nguồn được thêm, sửa, xóa theo nguồn.
- Mục nhận từ nguồn mà bạn sửa trên máy 2 thì giữ bản sửa; khi nguồn cũng sửa mục đó, bạn được hỏi.
- Mục bạn bỏ tick, hoặc trả lời giữ, sẽ không được đề nghị lại cho đến khi nguồn sửa nó.
- Thứ không đặt được trên máy 2 (quy tắc của interface không có, dải quá nhỏ) được liệt kê ở **Bỏ qua vì không hợp máy này**.

## Bảo mật
- Mỗi máy có khóa riêng; mã là dấu nhận dạng của khóa, lộ mã cũng không lấy được cấu hình. TLS 1.3, hai bên kiểm chứng lẫn nhau.
- Máy nguồn chỉ trả lời những máy có trong danh sách, và chỉ đưa các hạng mục kể trên.
> Máy 2 tin vào nguồn: hạng mục để **Tự động** thì ai chiếm được máy nguồn sẽ đổi được hạng mục đó ở máy 2 (kể cả thêm tài khoản). Quy tắc, mở cổng và người dùng nên để **Duyệt**.
