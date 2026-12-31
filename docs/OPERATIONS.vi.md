# Vận hành: cập nhật, nhật ký, mật khẩu

[README](../README.vi.md)

## Cập nhật

AiSense hỏi `vanthoi/AiSense` trên GitHub mỗi ngày. Bạn chưa đồng ý thì không cài gì.

- **Trên trang web:** **Hệ thống, Cập nhật, Cập nhật ngay**. Chỉ nhận bản có chữ ký của tác giả. Bản đang chạy được giữ lại; bản mới không khởi động đúng thì AiSense tự quay lại, và trang đó hiện nhật ký cập nhật để biết lỗi ở đâu.
- **Cài tay** (máy đang chạy 0.22.0 trở về trước phải làm một lần, vì chưa có nút cập nhật): tải bản mới, sao lưu (Chẩn đoán, Sao lưu & khôi phục), rồi chạy lệnh dưới đây. Card và cấu hình giữ nguyên; lỗi thì cũng tự quay lại.

```bash
tar xzf aisense-X.Y.Z-linux-amd64.tar.gz && cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh --lang vi
```

Cập nhật xong thì đăng nhập lại. Có hai máy (HA) thì cập nhật máy phụ trước.

## Cập nhật Ubuntu

Bản vá bảo mật của Ubuntu được cài **tự động**. Các cập nhật khác (thư viện, sửa lỗi) do quản trị cài: **Hệ thống, Cập nhật, Cập nhật Ubuntu**. Muốn tự động cả hai thì đánh dấu **Tự cài cả các cập nhật khác của Ubuntu** rồi **Áp dụng**; **không khuyến khích**, vì cập nhật lúc tải cao hoặc một thư viện bị lỗi có thể làm tường lửa chậm hoặc treo. Máy không bao giờ tự khởi động lại.

## Nhật ký và dung lượng ổ đĩa

- Để đỡ hao SSD, nhật ký DNS và DHCP nằm trong RAM, ghi xuống đĩa mỗi giờ và khi tắt máy; mất điện thì mất nhiều nhất một giờ đó. Đăng nhập SSH và lệnh chạy quyền root được ghi thêm vào tệp riêng, ép xuống đĩa ngay.
- Nhật ký nằm ở **Trạng thái, Nhật ký hệ thống**; tab **Cài đặt** cho biết nhật ký đang chiếm bao nhiêu và chỉnh giữ bao nhiêu ngày, bao nhiêu MB. Bản cài mới giữ 30 ngày.
- Mỗi ngày, nhật ký Ubuntu đã xoay vòng và báo cáo lỗi chương trình cũ hơn số ngày đó được xóa.
- Ổ đầy từ 90%: xóa gói cài đã tải, mọi nhật ký đã xoay vòng, báo cáo lỗi, và thu nhật ký hệ thống còn 200 MB. Không bao giờ xóa cấu hình, bản sao lưu, bản cũ để quay lại và dữ liệu plugin. Dọn rồi vẫn đầy thì chuông sẽ báo.

## Mật khẩu và key

- Mật khẩu quản trị được băm một chiều.
- Mật khẩu PPPoE, khóa VPN, API key của Claude và mật khẩu trong cài đặt plugin được mã hóa (AES-256-GCM) trước khi ghi ra đĩa, kể cả trong các bản cấu hình cũ. Trang web và trợ lý không bao giờ nhận được chúng. Ngoại lệ duy nhất là mã QR hoặc tệp của một thiết bị VPN, chỉ admin mở được.
- Khóa mã hóa gắn với từng máy và được `systemd-creds` bảo vệ. Chép tay file cấu hình sang máy khác vẫn dùng được, nhưng phải nhập lại các mật khẩu này.
- **Sao lưu** (mục Chẩn đoán, Sao lưu & khôi phục) tạo một file dùng được trên mọi máy, mã hóa bằng mật khẩu bạn chọn. Ở máy mới, cài AiSense, nạp file và nhập mật khẩu đó: mọi thứ trở lại, gồm cả các mật khẩu, và cấu hình WAN, LAN chuyển sang card mới. Không có mật khẩu thì không mở được file.
- Cách này bảo vệ bản sao và bản sao lưu file của AiSense. Nó không chống được người đã có quyền root hoặc có bản sao cả ổ đĩa; muốn chống trường hợp sau, hãy mã hóa cả ổ đĩa. Trang Tổng quan cảnh báo khi `sudo` không cần mật khẩu hoặc SSH cho dùng mật khẩu.
- Phiên đăng nhập chỉ dùng được từ địa chỉ đã đăng nhập. Nếu cookie của phiên bị dùng từ nơi khác, phiên kết thúc ngay và được ghi nhật ký.

## Card mạng

Card được đặt tên cố định `wan0`, `lan0`, `opt1`... theo MAC bằng file `/etc/systemd/network/10-aisense-*.link`, nên đổi khe cắm không làm lẫn WAN và LAN. File netplan cũ được chuyển vào `/var/lib/aisense/netplan-backup`. Thay card hoặc đổi vai trò: chạy lại `sudo aisense setup` rồi `sudo update-initramfs -u && sudo reboot`.

**Card quản trị (nên có, cần từ 3 card):** card `mgmt0` luôn mở SSH và trang web, không làm default route. Auto chọn card đang có phiên SSH nếu còn card khác ra được Internet; hoặc chỉ định `--mgmt ens34`. Vì không nhận default route, chỉ truy cập được từ máy cùng mạng với card này.

## Web và ứng dụng

Trạng thái, Giám sát, tab **Web và ứng dụng** cho biết mỗi thiết bị dùng web, ứng dụng nào, tốn bao nhiêu dung lượng, thời gian và vào bao nhiêu lần; Trạng thái, Giám sát, tab **Thiết bị** cho xem các thiết bị theo thời gian thực. Trang Web và ứng dụng mặc định tắt, chỉ quản trị viên bật và xem được. AiSense nghe DNS trong mạng và đếm dung lượng; nó thấy tên miền và địa chỉ IP nhưng không thấy đường link trang hay nội dung, và chỉ lưu tổng theo ngày và giờ. Cũng chặn được một trang hay ứng dụng cho một máy theo giờ (trừ máy dùng VPN; máy dùng DNS riêng vẫn nhận ra nhờ tên trang nói ra lúc mở kết nối HTTPS, trừ kết nối QUIC). Chuông sẽ báo khi một máy gửi đi nhiều bất thường, dấu hiệu có thể bị nhiễm mã độc (1 đến 31 ngày, bạn chọn). Máy dùng DNS riêng tư hoặc VPN sẽ hiện là không xác định, và địa chỉ dùng chung cho nhiều dịch vụ có thể bị tính nhầm. Hãy báo cho người liên quan và làm đúng luật nơi bạn ở.

## Trợ lý AI

Nhập API key của Claude, OpenAI hoặc Google bằng nút **Provider** ở trang Trợ lý AI. Với Claude, mặc định dùng `claude-opus-5-6` (yêu cầu lưu dữ liệu 30 ngày phía Anthropic); đổi bằng `AISENSE_MODEL` trong `/etc/aisense/aisense.env`. Không có key thì các phần khác vẫn chạy bình thường.

Trước câu hỏi đầu tiên, mỗi người dùng được xem những điều sau và phải bấm đồng ý; nút **Dữ liệu nào được gửi cho AI?** cho xem lại.

- Trợ lý chỉ làm việc khi bạn bấm Gửi. Nó không mở đường cho ai vào tường lửa của bạn.
- Nó không tự đổi gì và không chạy lệnh: nó chỉ soạn đề xuất, bạn bấm Áp dụng thì mới có hiệu lực. Nó không đổi được tài khoản, truy cập web, SSH, lệnh theo lịch, chứng chỉ, nguồn cập nhật và plugin.
- Để trả lời, nhà cung cấp bạn chọn nhận câu hỏi và những gì trợ lý tra cứu: cài đặt mạng và tường lửa, cài đặt plugin, trạng thái máy và nhật ký tường lửa.
- Đã loại bỏ trước khi gửi: mật khẩu, tài khoản PPPoE, API key, token và khóa VPN. Ô cài đặt của plugin chỉ được loại nếu plugin khai đó là mật khẩu.
- Địa chỉ IP, MAC và tên thiết bị vẫn được gửi để trợ lý trả lời được. Đừng gõ mật khẩu vào ô hỏi.
- Không gửi gì cho tác giả AiSense. Nhà cung cấp xử lý dữ liệu theo điều khoản riêng của họ.

## Ngôn ngữ

Mặc định là tiếng Anh. Đổi trên trang web ở ô chọn ngôn ngữ (mỗi trình duyệt tự nhớ). Dòng lệnh: `./install.sh --lang vi`, hoặc đặt biến ngay sau `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Nhật ký trong máy luôn ghi tiếng Anh, trang web dịch khi hiển thị.

## Gỡ AiSense
Có hai cách gỡ. Cả hai đều xóa chương trình, dịch vụ và quy tắc tường lửa; khác nhau ở chỗ **cài đặt của bạn còn hay mất**.
|Bạn muốn|Dùng cách|
|---|---|
|Bỏ hẳn AiSense, trả máy lại cho Ubuntu, không để lại mật khẩu hay cấu hình|Gỡ sạch (`--purge`)|
|Tạm gỡ rồi cài lại trên đúng máy này với cấu hình cũ|Gỡ giữ cấu hình (`--keep`)|
|Chuyển sang máy khác|Tải file sao lưu trước, rồi gỡ sạch máy cũ|
> Muốn **nâng cấp** hay sửa lỗi thì không cần gỡ: chạy `sudo ./install.sh` của bản mới đè lên, hoặc cập nhật ngay trên trang web.


### Chuẩn bị (cả hai cách)
1. Ngồi trước máy, hoặc mở console (máy ảo, IPMI). Sau khi gỡ, **địa chỉ IP của máy có thể đổi** và phiên SSH hay trang web đang mở sẽ không nối lại được.
2. Nếu máy đang làm tường lửa cho cả mạng: cắm thiết bị thay thế trước, vì sau khi gỡ và khởi động lại, mạng trong không còn được cấp địa chỉ và không ra Internet qua máy này.
3. Vào **Chẩn đoán › Sao lưu & khôi phục**, tải một **file sao lưu** về máy tính của bạn và ghi lại mật khẩu sao lưu. Kể cả khi định giữ cấu hình, nên có bản này.
4. Tìm thư mục gói đã giải nén (`aisense-X.Y.Z-linux-amd64`). Không còn thì tải lại **đúng phiên bản đang chạy** ở [trang Releases](https://github.com/vanthoi/AiSense/releases); xem phiên bản bằng lệnh `aisense version`.

### Gỡ sạch
1. Vào thư mục gói và chạy:
```
cd aisense-X.Y.Z-linux-amd64
sudo ./uninstall.sh --purge
```
2. Đợi dòng báo đã gỡ cùng cài đặt, tài khoản và nhật ký.
3. Nếu bạn đang nối bằng SSH: **đừng đóng phiên này**, mở thêm một phiên mới và đăng nhập thử.
4. Khởi động lại:
```
sudo reboot
```
5. Đăng nhập lại (địa chỉ có thể đã đổi; xem trên màn hình máy hoặc ở modem), rồi kiểm tra không còn gì của AiSense:
```
command -v aisense
systemctl list-units --all 'aisense*'
sudo nft list tables
ls -d /etc/aisense* /var/lib/aisense* /etc/ssh/aisense 2>/dev/null
```
Kết quả đúng: lệnh đầu và lệnh cuối không in gì, lệnh thứ hai báo 0 mục, và không có bảng nào tên `aisense`.

6. Tùy chọn: bỏ các gói Ubuntu mà AiSense hoặc dịch vụ đã cài. Chỉ bỏ gói bạn **không dùng cho việc khác**. Xem gói nào đã được cài thêm trong `/var/log/apt/history.log` (cài không có Internet thì xem `/var/log/dpkg.log`), rồi:
```
sudo apt remove dnsmasq
sudo apt remove suricata unbound openvpn keepalived conntrackd snmpd
sudo apt autoremove
```
Dòng thứ hai chỉ gồm ví dụ các gói của dịch vụ; gói nào máy không có thì bỏ khỏi lệnh.
> **Không** gỡ `nftables`, `chrony`, `netplan.io`, `systemd`, `openssh`: đó là phần của Ubuntu.


7. Tùy chọn: xóa thư mục gói đã giải nén, file `.tar.gz`, và file `~/.ssh/authorized_keys.before-uninstall` nếu có (sau khi chắc chắn đăng nhập được).
- Nhật ký hệ thống của Ubuntu vẫn còn những dòng AiSense đã ghi. Muốn xóa thì `sudo journalctl --rotate && sudo journalctl --vacuum-time=1s`; lệnh này xóa **toàn bộ** nhật ký hệ thống cũ, không riêng của AiSense.

### Gỡ giữ cấu hình
1. Vào thư mục gói và chạy:
```
cd aisense-X.Y.Z-linux-amd64
sudo ./uninstall.sh --keep
```
2. Đợi dòng báo đã gỡ, cài đặt còn trong `/etc/aisense`, `/var/lib/aisense`.
3. Đang nối bằng SSH thì mở thêm một phiên mới đăng nhập thử, rồi `sudo reboot`.

Những thứ được giữ:
|Nơi|Gồm|
|---|---|
|`/etc/aisense`|Cấu hình (card, VLAN, quy tắc, NAT, VPN, dịch vụ), tài khoản và mật khẩu, khóa mã hóa, chứng chỉ trang web|
|`/var/lib/aisense`|Lịch sử cấu hình, nhật ký của AiSense, số liệu đã thu|
|`/var/lib/aisense-plugins` và các thư mục `/var/lib/aisense-*`|Plugin đã cài và dữ liệu của chúng|
> Các thư mục này chứa mật khẩu và khóa. Máy định đem cho người khác thì gỡ sạch.


### Cài lại sau khi gỡ giữ cấu hình
1. Dùng gói **cùng phiên bản hoặc mới hơn**, trên đúng máy đó, không cài lại Ubuntu (khóa giải mã mật khẩu gắn với bản Ubuntu đang có):
```
cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh --lang vi
```
2. Trình cài hỏi **có dùng lại cài đặt cũ không**. Trả lời `y` (hoặc Enter) để dùng lại. Trả lời `n` thì bộ cũ được cất sang `/etc/aisense.old-<ngày>` và cài như máy mới.
3. `sudo reboot`, rồi đăng nhập bằng địa chỉ và mật khẩu cũ.
- Đủ các card mạng như trước thì giữ nguyên mọi thứ: card, VLAN, bridge, quy tắc, dịch vụ, plugin, không hỏi gán card (từ bản 0.22.5).
- Thiếu hoặc đã thay card: trình cài hỏi gán lại card. Quy tắc, alias, DHCP và mật khẩu được giữ, nhưng **VLAN và bridge bị bỏ**, phải tạo lại; nếu còn quy tắc trỏ tới interface đã mất thì trình cài báo lỗi và dừng. Khi đó trả lời `n` ở bước 2 (hoặc chạy lại và cài mới), rồi khôi phục từ file sao lưu.

### Gỡ xong còn gì, mất gì
|Phần|Sau khi gỡ (cả hai cách)|
|---|---|
|Dịch vụ, quy tắc nftables, tài khoản hệ thống của AiSense|Gỡ hết|
|Mạng|Trở về cấu hình netplan trước khi cài. Địa chỉ IP của máy có thể khác, LAN không còn được cấp DHCP và không còn ra Internet qua máy này|
|SSH|Trở về như Ubuntu trước đó. Khóa đã chấp nhận trong AiSense được ghi lại vào `~/.ssh/authorized_keys`; tệp cũ giữ bên cạnh, đuôi `.before-uninstall` (từ bản 0.22.5)|
|Gói Ubuntu đã cài thêm (dnsmasq, Suricata…)|Vẫn còn trên máy (dnsmasq, Suricata đã tắt)|

