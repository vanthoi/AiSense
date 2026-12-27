# AiSense

[English](README.md) | Tiếng Việt

Tường lửa và router cho Ubuntu, quản lý qua web, có trợ lý AI. Lấy cảm hứng từ cách làm việc của pfSense nhưng viết mới hoàn toàn bằng Go trên nftables: không chứa mã pfSense và không liên quan tới Netgate.

## Tính năng bản 0.22

- Plugin kiểu Packages của pfSense: chọn trong danh sách rồi bấm cài, hoặc tự nhập địa chỉ plugin riêng. Danh sách: [AiSense-Plugins](https://github.com/vanthoi/AiSense-Plugins).
- Thiết lập tường lửa nâng cao: thời gian chờ kết nối, chuẩn hóa gói tin, proxy TFTP, alias bằng tên miền.
- Trợ lý AI chọn được Claude, ChatGPT hoặc Gemini.
- Tự kiểm tra bản mới và báo trên trang Tổng quan.

- Băng thông: tốc độ tải xuống và tải lên của từng WAN, xếp hàng bằng CAKE để một máy tải không làm game và cuộc gọi phải chờ.
- Chẩn đoán: ping, traceroute, tra DNS, thử cổng, ARP/NDP, đường đi, kết nối, cổng đang mở, tiến trình, luật đang chạy, bắt gói tin (pcap), khởi động lại và tắt máy.
- Wake-on-LAN, DNS động, lịch cho luật, giới hạn tốc độ theo máy, Virtual IP, biểu đồ một tuần, chứng chỉ web riêng, danh sách bản cập nhật, khôi phục mặc định luật và dịch vụ.
- Trang chặn: tên miền bị chặn có thể hiện danh sách nào chặn nó (chỉ http; https bị từ chối ngay).
- Ngày giờ, múi giờ và NTP; tên miền LAN, tên máy, chuyển tiếp tên miền và chống rebinding cho DNS.
- Chặn theo danh sách như pfBlockerNG: địa chỉ xấu (IPv4 và IPv6, chiều vào, ra hoặc cả hai) và tên miền (quảng cáo, theo dõi, mã độc, người lớn) theo các danh sách do nơi khác cập nhật, có sẵn nguồn để tick chọn. Chế độ chỉ theo dõi, mục tự cho phép và tự chặn, báo cáo theo danh sách, địa chỉ, tên và máy, quốc gia khi có key MaxMind miễn phí, một nút trong cảnh báo để cho qua. Mặc định tắt.
- Giám sát dịch vụ cả máy chủ SSH: phát hiện khi nó treo, hoặc vẫn chạy dù đã tắt
- IPv6 theo kiểu pfSense: WAN dùng DHCPv6 (có xin dải địa chỉ), SLAAC hoặc tĩnh, chạy được cả qua PPPoE; LAN đi theo dải của WAN hoặc tĩnh; Router Advertisement riêng cho từng LAN với các chế độ như pfSense (Router Only, Unmanaged, Stateless, Assisted, Managed), và máy chủ DHCPv6 bật tắt riêng; NAT66 khi không được chia dải. Chưa dùng được qua PPPoE.
- DHCP relay và DHCPv6 relay tới máy chủ ở mạng khác
- VPN (WireGuard): vào mạng nhà từ điện thoại hoặc laptop bằng cách quét mã QR. Chọn cho từng thiết bị: chỉ mạng nhà (game và web vẫn đi thẳng) hoặc tất cả; và có được mở trang quản trị hay không. Dùng WireGuard có sẵn trong kernel, không cần cài thêm gói. Khóa được mã hóa trên đĩa và nằm trong bản sao lưu.
- IPsec (strongSwan): đường hầm tới cổng khác như pfSense (IKEv2/IKEv1, khóa chia sẻ trước), và VPN có sẵn trong Windows, iPhone, Mac, Android (IKEv2 với tên đăng nhập và mật khẩu). Chỉ cài khi dùng.
- OpenVPN: máy chủ tự tạo chứng chỉ, mỗi người một file `.ovpn`; và kết nối tới máy chủ OpenVPN ở nơi khác. Gói `openvpn` chỉ được cài khi bật.
- IPTV (IGMP proxy), UPnP IGD & PCP, thông báo qua email/Telegram/webhook, lệnh theo lịch, biểu đồ và lưu lượng theo máy.
- VPN nối hai nơi (site-to-site, WireGuard): nối mạng nơi khác với mạng của bạn; bên kia dùng AiSense, pfSense hoặc thiết bị WireGuard bất kỳ. Chọn bên kia được vào những gì; tên miền đổi IP thì tự theo; dữ liệu gửi cho bên kia không bao giờ đi ra khi chưa mã hóa.
- Trang SSH: tắt, chỉ dùng khóa hoặc cho cả mật khẩu, đổi cổng, tạo hoặc dán khóa cho từng tài khoản. Chưa lưu thì AiSense không đụng tới; thay đổi làm bạn mất kết nối sẽ tự hoàn tác.
- Tường lửa, Chống tấn công: khóa tạm kẻ quét cổng và dò mật khẩu phía WAN, cấm SSH và đăng nhập với máy trong LAN dò mật khẩu, giới hạn kết nối vào cổng NAT, báo khi bị dồn dập hoặc tăng đột ngột, danh sách địa chỉ bị khóa. Chỉ dùng nftables, không thêm gói.
- Dịch vụ, Giám sát dịch vụ: tự chạy lại DHCP/DNS, PPPoE và mạng khi bị dừng. PPPoE tự kết nối lại sau thời gian chỉnh được và đóng phiên cũ còn sót sau khi mất điện.
- Dịch vụ, Sao lưu tự động: cứ 30 phút (chỉnh được) lưu cài đặt lõi (không gồm plugin) nếu có thay đổi, có mã kiểm tra. File hỏng do mất điện được khôi phục khi khởi động, trước khi có mạng; nếu không nạp được file rule nào, mọi thứ bị chặn trừ quản trị từ bên trong.
- Chống tấn công cho cả IPv6: quét cổng, dò tìm máy, dò mật khẩu và dồn kết nối; kẻ tấn công bị chặn theo cả dải /64
- Gán card mạng ngay trên trang web: chọn card nào là WAN, LAN, đổi card cho nhau, thêm hoặc xóa interface. Có hiệu lực ngay và tự trở về nếu không xác nhận
- DHCP relay và DHCPv6 relay tự viết: nhiều máy chủ, circuit ID và agent ID (option 82), dùng được cả với LAN đi theo dải của WAN
- Cổng mạng như pfSense, nằm trong các tab ở trang gán card: nhóm interface (một rule cho nhiều interface, xét trước rule riêng), VLAN có độ ưu tiên 802.1p, bridge (nhiều card thành một LAN), PPPs (PPPoE trên card hoặc VLAN, chuyển card trong một bước)
- Nhiều WAN như pfSense (Hệ thống, Định tuyến): WAN thứ hai tự thay khi đứt dây hoặc khi đường còn dây nhưng mất Internet, nhóm gateway có bậc và tỉ lệ để chia tải, giới hạn mất gói và độ trễ, chọn gateway cho từng rule (có thể bắt buộc chỉ đi đường đó), route tĩnh. Nhiều kết nối PPPoE, mỗi đường quay số riêng. Mở cổng, trang quản trị và VPN trả lời được trên mọi WAN
- Phát Wi-Fi: 2.4 và 5 GHz, thêm 6 GHz nếu card và quốc gia cho phép; Wi-Fi 6 trở xuống, WPA2/WPA3, chung mạng LAN hoặc mạng riêng. Cần card phát được Wi-Fi và hai gói hostapd, iw của Ubuntu, trang web sẽ cài khi bạn bấm nút
- Nhật ký DHCP và DNS tách riêng
- Trang interface bố trí giống pfSense: bật/tắt, kiểu kết nối, MAC, MTU, MSS, IP tĩnh, PPPoE, chặn nguồn nội bộ và bogon (áp dụng cả với NAT cổng). PPPoE dùng MTU 1492; 1500 chỉ chạy khi nhà mạng hỗ trợ RFC 4638.
- Rule theo interface (cho phép, chặn, từ chối), xét từ trên xuống, mặc định chặn; alias; IPv4 và IPv6
- WAN dùng DHCP, IP tĩnh hoặc PPPoE
- Đổi địa chỉ MAC của card (cho nhà mạng chỉ nhận thiết bị đã đăng ký) và giới hạn MSS theo từng interface
- Nhiều người dùng: toàn quyền hoặc chỉ xem, một danh sách chung cho mọi dịch vụ
- Sao lưu & khôi phục trên mọi máy, mã hóa bằng mật khẩu bạn chọn
- Giao diện tiếng Anh và tiếng Việt
- NAT ra Internet tự động, port forward, luật nổi, LAGG, đường hầm GRE và GIF, NAT reflection, NAT 1:1, NAT đi ra (tự động, kết hợp, thủ công, tắt)
- DNS: chuyển tiếp, mã hóa (DNS over TLS) hoặc tự phân giải (unbound), có DNSSEC
- DHCP server, DNS chuyển tiếp (dnsmasq), mã hóa DNS (DNS over TLS, systemd-resolved)
- Nhật ký tường lửa, thống kê nguồn và cổng bị chặn, dấu hiệu quét cổng
- Bản nháp, chạy thử, xác nhận: không xác nhận trong 60 giây (180 giây nếu đổi địa chỉ) thì tự khôi phục. Khởi động lại cũng khôi phục.
- Kiểm tra toàn vẹn mỗi phút: rule trong kernel hoặc file khởi động bị sửa, xóa, chèn thêm thì tự khôi phục và cảnh báo. Không chống được kẻ đã có quyền root, vì họ tắt được cả AiSense.
- Trang quản trị chạy tách khỏi quyền root: `aisense-web` nghe từ mạng bằng một người dùng không có quyền gì, không thấy cấu hình, khóa hay chương trình nào của máy. Phần thay đổi tường lửa chỉ nhận yêu cầu qua socket nội bộ, tự kiểm tra đăng nhập từng yêu cầu, và chỉ giữ các quyền mà tường lửa cần.
- Nhật ký chỉ đúng chỗ lỗi: mỗi dòng ghi module, file mã nguồn và số dòng. `sudo aisense log -level detail` xem mọi phần theo thứ tự thời gian, trang Nhật ký lọc và tải về được. Không bao giờ ghi mật khẩu.
- Tự cứu khi Ubuntu cập nhật hỏng, kể cả lúc mất Internet: giữ bản sao nft đang chạy tốt và gói của nftables, dnsmasq, iproute2, tự thử sau mỗi lần cập nhật, hỏng thì tự quay lại và chỉ tạm dừng đúng bản cập nhật lỗi. Nếu không nạp được rule nào thì tắt WAN chứ không mở toang.
- Trợ lý AI đọc cấu hình và log, đề xuất thay đổi. Đề xuất chỉ vào bản nháp sau khi bạn duyệt.
- Nhật ký gộp: tường lửa, PPPoE, DHCP và DNS, card mạng, AiSense, từng plugin
- Plugin cài từ địa chỉ GitHub, chạy cô lập, chỉ đề xuất đổi rule. Quy chuẩn cho người viết: [PLUGIN.md](docs/PLUGIN.vi.md)

Chưa có: IDS/IPS, HA, RADIUS/LDAP, captive portal.

## Cài đặt

Yêu cầu: Ubuntu Server 26.04 trở lên, máy 64-bit Intel/AMD, dùng netplan, **tối thiểu 2 card mạng**. Nên cài trên máy dành riêng.

Tải bản mới nhất ở trang [Releases](https://github.com/vanthoi/AiSense/releases): hai file `.tar.gz` và `.tar.gz.sha256`. Đổi `0.22.0` dưới đây thành số phiên bản bạn tải.

```bash
sha256sum -c aisense-0.22.0-linux-amd64.tar.gz.sha256   # phải báo OK
tar xzf aisense-0.22.0-linux-amd64.tar.gz && cd aisense-0.22.0-linux-amd64
sudo ./install.sh --lang vi   # hỏi chọn auto hoặc gán thủ công
sudo reboot
```

Không cần hỏi: `sudo ./install.sh --auto --yes`, hoặc chỉ định `--wan ens33 --lan 00:0c:29:aa:bb:cc`. Xem trước mà không ghi gì: `./aisense setup --auto --yes --dry-run`.

Card được đặt tên cố định `wan0`, `lan0`, `opt1`... theo MAC bằng file `/etc/systemd/network/10-aisense-*.link`, nên đổi khe cắm không làm lẫn WAN và LAN. File netplan cũ được chuyển vào `/var/lib/aisense/netplan-backup`. Thay card hoặc đổi vai trò: chạy lại `sudo aisense setup` rồi `sudo update-initramfs -u && sudo reboot`.

**Card quản trị (nên có, cần từ 3 card):** card `mgmt0` luôn mở SSH và trang web, không làm default route. Auto chọn card đang có phiên SSH nếu còn card khác ra được Internet; hoặc chỉ định `--mgmt ens34`. Vì không nhận default route, chỉ truy cập được từ máy cùng mạng với card này.

Mở `https://<IP LAN>:8443`, tài khoản `admin`. Chứng chỉ tự ký nên trình duyệt sẽ cảnh báo. Quên mật khẩu: `sudo aisense passwd`. Gỡ: `sudo ./uninstall.sh`.

## Cập nhật

AiSense hỏi GitHub mỗi ngày và **chỉ báo** khi có bản mới, không tự cài. Đặt nguồn ở trang **Updates**, ô máy chủ cập nhật: `vanthoi/AiSense`.

Để nâng cấp: tải bản mới, sao lưu (Chẩn đoán, Sao lưu & khôi phục), rồi:

```bash
tar xzf aisense-X.Y.Z-linux-amd64.tar.gz && cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh --lang vi   # máy đã cài thì chỉ nâng cấp, giữ nguyên card và cấu hình
sudo reboot
```

## Plugin

Trang **Hệ thống, Plugins** hiện danh sách từ [AiSense-Plugins](https://github.com/vanthoi/AiSense-Plugins). Trước khi cài, AiSense cho xem quyền plugin xin, gói cần cài và kho phần mềm (nếu có). Plugin riêng: dán địa chỉ GitHub hoặc tải file lên. Cách viết: [PLUGIN.vi.md](docs/PLUGIN.vi.md).

## Trợ lý AI

Nhập API key của Claude, OpenAI hoặc Google bằng nút **Provider** ở trang Trợ lý AI. Với Claude, Mặc định dùng `claude-opus-5-6` (yêu cầu lưu dữ liệu 30 ngày phía Anthropic); đổi bằng `AISENSE_MODEL` trong `/etc/aisense/aisense.env`. Khi bạn hỏi, câu hỏi, cấu hình (không gồm mật khẩu), trạng thái và log liên quan, trong đó có địa chỉ IP, được gửi tới nhà cung cấp bạn chọn. Không có key thì các phần khác vẫn chạy bình thường.

## Mật khẩu và key

- Mật khẩu quản trị được băm một chiều.
- Mật khẩu PPPoE, khóa VPN, API key của Claude và mật khẩu trong cài đặt plugin được mã hóa (AES-256-GCM) trước khi ghi ra đĩa, kể cả trong các bản cấu hình cũ. Trang web và trợ lý không bao giờ nhận được chúng. Ngoại lệ duy nhất là mã QR hoặc tệp của một thiết bị VPN, chỉ admin mở được.
- Khóa mã hóa gắn với từng máy và được `systemd-creds` bảo vệ. Chép tay file cấu hình sang máy khác vẫn dùng được, nhưng phải nhập lại các mật khẩu này.
- **Sao lưu** (mục Chẩn đoán, Sao lưu & khôi phục) tạo một file dùng được trên mọi máy, mã hóa bằng mật khẩu bạn chọn. Ở máy mới, cài AiSense, nạp file và nhập mật khẩu đó: mọi thứ trở lại, gồm cả các mật khẩu, và cấu hình WAN, LAN chuyển sang card mới. Không có mật khẩu thì không mở được file.
- Cách này bảo vệ bản sao và bản sao lưu file của AiSense. Nó không chống được người đã có quyền root hoặc có bản sao cả ổ đĩa; muốn chống trường hợp sau, hãy mã hóa cả ổ đĩa. Trang Tổng quan cảnh báo khi `sudo` không cần mật khẩu hoặc SSH cho dùng mật khẩu.
- Phiên đăng nhập chỉ dùng được từ địa chỉ đã đăng nhập. Nếu cookie của phiên bị dùng từ nơi khác, phiên kết thúc ngay và được ghi nhật ký.

## Ngôn ngữ

Mặc định là tiếng Anh. Đổi trên trang web ở ô chọn ngôn ngữ (mỗi trình duyệt tự nhớ). Dòng lệnh: `./install.sh --lang vi`, hoặc đặt biến ngay sau `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Nhật ký trong máy luôn ghi tiếng Anh, trang web dịch khi hiển thị.

Cách thêm câu mới hoặc ngôn ngữ mới: [CONTRIBUTING.md](docs/CONTRIBUTING.md).

## Phát triển

```bash
make build      # dùng /mnt/aisense-ram/gocache nếu có
make test       # unit test
make e2e        # gói tin thật qua nftables trong namespace, không cần root
make package    # dist/aisense-X.Y.Z-linux-amd64.tar.gz
```

`internal/config` mô hình và kiểm tra hợp lệ; `compile` sinh nftables, dnsmasq, netplan, .link; `engine` nháp, áp dụng, khôi phục; `nic` nhận diện card; `netlog` log; `ai` trợ lý; `plugin` cài và cô lập plugin; `pppoe` kết nối PPPoE; `wg` WireGuard qua netlink; `web` API và giao diện.
