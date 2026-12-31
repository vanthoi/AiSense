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

Gỡ AiSense: vào thư mục gói đã giải nén (không còn thì tải lại đúng bản) rồi chạy `sudo ./uninstall.sh`. Nó hỏi có xóa luôn cài đặt không. `--purge` xóa hết, `--keep` giữ lại để cài lại sau. Gỡ xong khởi động lại máy.

## Gỡ xong còn gì, mất gì

|Phần|Sau khi gỡ|
|---|---|
|Dịch vụ, luật nftables, tài khoản hệ thống của AiSense|Gỡ hết|
|Mạng|Trở về cấu hình netplan trước khi cài. **Địa chỉ IP của máy có thể khác**, LAN không còn được cấp DHCP và không còn ra Internet qua máy này|
|SSH|Trở về như Ubuntu trước đó. Khóa đã chấp nhận trong AiSense được ghi lại vào `~/.ssh/authorized_keys`; tệp cũ giữ bên cạnh, đuôi `.before-uninstall` (từ bản 0.22.5)|
|Cài đặt, tài khoản, nhật ký|Giữ trong `/etc/aisense`, `/var/lib/aisense`, trừ khi chọn xóa|
|Gói Ubuntu đã cài thêm (dnsmasq, chrony, Suricata…)|**Vẫn còn** trên máy (dnsmasq, Suricata đã tắt). Muốn bỏ thì dùng `sudo apt remove tên-gói`|

> Trước khi gỡ: chuẩn bị đường vào máy bằng màn hình, bàn phím hoặc console, và tải một bản sao lưu nếu có thể còn dùng lại. Đang là tường lửa của cả mạng thì cắm thiết bị thay thế trước.
