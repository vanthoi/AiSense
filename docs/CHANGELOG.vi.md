# Những thay đổi

[English](CHANGELOG.md) | Tiếng Việt

## 0.22.8 (02/01/2027)

**Sửa**
- Ubuntu cập nhật thư viện mà PPPoE dùng không còn làm PPPoE bị khởi động lại; lần khởi động sau nó mới dùng thư viện mới.
- Mất kết nối với tường lửa, trang không còn bảo kiểm tra VPN; khi khởi động lại thì đếm giây.
- Lưu mạng Wi-Fi mà không đổi gì không còn chuyển nó vào LAN.
- Từ chối giá trị thời gian chặn và múi giờ quá lớn; bản lưu của danh sách chặn đã xóa được dọn.

**Thêm**
- Xóa hoặc thu hẹp quy tắc, chuyển tiếp cổng, quyền VPN thì cắt các kết nối đang dùng quyền đó.
- Khi cập nhật AiSense có thể tích để khởi động lại luôn PPPoE.
- Thêm giải thích dưới các ô nhập và sau nút "i".

## 0.22.7 (02/01/2027)

**Sửa**
- Bỏ tùy chọn **Don't-Fragment** (Cài đặt chung, Nâng cao): nhân Ubuntu hiện nay bỏ qua lệnh này nên nó không có tác dụng.
- VLAN trên một card nay được gỡ khỏi hệ thống cùng interface của nó; trước đây thiết bị còn sót làm card bên dưới bị lỗi khi tạo lại VLAN.

**Thêm**
- **Máy khách** (Tường lửa): thiết bị chưa từng thấy được báo; bạn chọn là nội bộ, máy khách hay chặn, hoặc cho máy lạ tự thành máy khách. Máy khách: được dùng Internet hay không, mạng và địa chỉ nội bộ được vào, cổng, tốc độ, giờ; không bao giờ vào trang quản trị hay SSH.
- **Mạng khách** (trang Máy khách): một hộp thoại tạo VLAN hoặc dùng một card, kèm địa chỉ, DHCP và quy tắc, và thu hồi khi bỏ; hoặc áp giới hạn khách cho một mạng có sẵn. Mọi thiết bị ở đó là máy khách. Mạng do nó tạo được sửa ngay trong hộp này (tên, card, VLAN, địa chỉ, dải cấp).
- Tin thông báo dễ đọc hơn: mỗi dòng có hình theo loại việc, việc khẩn có thêm 🚨 phía trước; tin chat không còn dòng tiêu đề, trừ khi tường lửa được đặt tên riêng.
- Tin chat quá dài được chia thành nhiều tin: trước đây Discord cắt mất phần cuối, Telegram từ chối cả tin.
- Trong lúc AiSense khởi động lại (ví dụ khi cập nhật), trang được khóa và tự chạy tiếp; không còn bấm vào rồi mất mà không biết.
- Máy trong mạng khách đổi tên và xóa được (trước đó bị từ chối vì "không biết thiết bị"). Máy đã rời mạng, xóa rồi không còn hiện lại ngay.
- Nút "i" cạnh mọi ô chọn lịch, có liên kết tới trang Lịch.
- "Có máy lạ vào mạng" là một dòng riêng trong Thông báo (trước đó gộp chung với tin tấn công).
- Tin Telegram và webhook không còn lặp lại sự việc mới nhất.
- Tin báo tấn công có một dòng cho mỗi loại vi phạm, kèm các địa chỉ bị chặn (ghi tên 10 địa chỉ, còn lại ghi số lượng).
- Trên điện thoại, Web và ứng dụng hiện danh sách ngắn kèm nút xem tất cả; trang Máy khách ẩn máy nội bộ; Mở web dùng cổng 80 khi máy mở cả hai.
- Alias nhận cả dấu phẩy; dải DHCP của máy chủ mới được điền sẵn theo địa chỉ mạng.
- **Trẻ em** (plugin, cần thì mới cài): lọc web trên thiết bị bạn tick, trong nhà và qua VPN. Chặn web người lớn và tìm kiếm an toàn, cờ bạc, ứng dụng kèm logo, VPN và DNS mã hóa, trang bạn tự thêm; giờ tắt mạng, "Tắt mạng ngay", "Cho thêm 30 phút"; chỉ ghi tên miền khi bạn bật theo dõi. Dữ liệu của nó không bao giờ nằm trong bản sao lưu.
- Cho người viết plugin: quyền `filter` (trả lời DNS cho thiết bị được chọn, cắt Internet của chúng) và form trên trang plugin.
- **Chặn quốc gia** (Tường lửa, Chặn theo danh sách): mỗi nước một dòng, chọn Chặn vào, Chặn ra, Chặn cả 2 hoặc Không chặn, hoặc chỉ ghi log.
- **Giới hạn thiết bị** (Tường lửa): thiết bị được chọn chỉ ra được tên miền, địa chỉ và cổng bạn liệt kê, dù quy tắc cho phép gì; có chế độ chỉ ghi log.
- Máy đã nhận IP: nút **Mở web** cho máy có trang web, nút **Đánh thức** cho máy tính đang tắt.
- **Suricata IPS** (plugin 1.1.0, mặc định tắt): chặn gói tấn công trước khi đi qua. Hai chế độ: xét toàn bộ kết nối (mặc định), hoặc chỉ phần đầu (nhanh hơn nhiều, bảo vệ ít hơn). Khi Suricata khởi động, dừng hay treo thì gói đi qua không kiểm tra.
- Trợ lý AI xem được: đường Internet (ping, trễ, mất gói), danh sách máy, lưu lượng từng máy, kết nối VPN.
- Dữ liệu về người dùng chỉ được gửi sau khi bạn **cho phép** trên bảng hiện ra giữa câu hỏi. Hai nhóm: thông tin các máy; nhật ký tường lửa và VPN. Đã cho phép thì không hỏi lại trong cuộc trò chuyện đó.
- Câu hỏi chưa rõ máy nào, trang nào, từ lúc nào thì trợ lý hỏi lại trước.

## 0.22.6 (01/01/2027)

**Thêm**
- Quy tắc Chặn/Từ chối có ô **Cắt kết nối đang mở**: cắt ngay khi áp dụng, đúng nguồn, đích, giao thức, cổng của quy tắc.
- Danh sách quy tắc báo quy tắc **không bao giờ khớp** vì quy tắc đứng trước đã bắt hết (hoặc thừa, nếu cùng hành động).
- **DNS mã hóa**: đường mạng hỗ trợ thì gợi ý bật (không bật sẵn), có nút "i" giải thích.
- DNS mã hóa không trả lời: cảnh báo ở Tổng quan và gửi qua kênh thông báo (nhóm Internet).
- Lỗi liên tục 1 phút mà DNS thường vẫn được: tạm dùng DNS thường, tự bật lại mã hóa sau ít nhất 5 phút. Ô "Không bao giờ hỏi không mã hóa" để tắt.

**Sửa**
- Danh sách chặn HaGeZi (Pro, Threat Intelligence) không tải được vì GitHub khóa tài khoản tác giả. Chuyển sang bản GitLab của tác giả; link đã lưu trên máy được đổi tự động.
- Cập nhật AiSense không còn khởi động lại PPPoE (rớt mạng vài giây) khi mã PPPoE không đổi. Lần cập nhật đầu tiên lên bản này vẫn khởi động lại một lần.
- Giao diện và tài liệu tiếng Việt dùng "quy tắc" thay cho "luật", "rule" (menu giữ tên Rules).
- Đường kẻ ở các bảng tô sọc, và tên thiết bị trong danh sách, đã nhìn thấy rõ.
- Cập nhật qua web xong thì xóa bản đã tải về (khoảng 50 MB trên đĩa).
- Trên điện thoại, các bảng xếp lại thành thẻ hai cột thẳng hàng; trang Gateways ghi rõ dòng nào IPv4, dòng nào IPv6.
- Trang Tổng quan trên máy tính xếp lại hai cột; thanh CPU, bộ nhớ, ổ đĩa không còn trông như đầy.
- WireGuard "Tự tạo địa chỉ": thiết bị nay dùng IPv6 cho trang có cả hai. Địa chỉ cũ (`fd…`) bị xếp sau IPv4 nên gần như không dùng IPv6. Mạng đã đặt trước giữ địa chỉ cũ; muốn đổi thì chọn "Lấy địa chỉ từ WAN", lưu, chọn lại "Tự tạo địa chỉ", rồi quét lại mã QR.
- Hai chức năng không còn dùng chung được một địa chỉ (cổng mạng, IP ảo, WireGuard, OpenVPN, IPsec, máy chủ PPPoE, site-to-site); thông báo ghi rõ chức năng nào đang giữ. Dải IPv6 tự sinh tự né dải đã dùng.
- Số ping (Tổng quan và Gateways) ghi rõ ping đến đâu, ví dụ "đến DNS Google"; nút "i" liệt kê các địa chỉ được ping, số đó chỉ đúng với các máy chủ ấy, và đổi ở đâu.
- Bản sao lưu nay có cả mã voucher của captive portal. Nạp bản sao lưu hay lịch sử cũ không bị từ chối vì những chỗ trùng địa chỉ mà bản cũ cho phép.
- Bấm Áp dụng hai lần liền không còn hiện lỗi "thay đổi trước vẫn đang chờ xác nhận": nút tắt trong lúc đang áp dụng.
- Đồ thị Giám sát ghi mức cao nhất của khoảng đang chọn thay vì trần của thang đo (100%); ở 30 ngày và 1 năm là phút cao nhất, không phải trung bình giờ cao nhất.

## 0.22.5 (31/12/2026)

**Thêm**
- Dấu **?** ở mỗi trang của web quản trị mở đúng mục hướng dẫn trên website.
- Trang Cập nhật cho biết Ubuntu tự vá bảo mật, và có công tắc tự cài cả các cập nhật khác (mặc định tắt, không khuyến khích).
- **Đồng bộ giữa các nơi**: một máy làm nguồn, các nơi khác lấy về những hạng mục đã chọn (quy tắc đánh dấu dùng chung, alias, lịch, tên DNS, chặn danh sách, người dùng, mở cổng, băng thông, DHCP, địa chỉ LAN); mỗi hạng mục chọn tự động hoặc duyệt rồi mới áp dụng; mục riêng vẫn giữ; bạn chọn mạng nào ứng với mạng nào, và được hỏi khi có quy tắc trùng.
- Cài đặt chung: **Chỉ các địa chỉ này được quản trị** (SSH và trang web); đổi lớp mạng LAN mà danh sách chưa có lớp mới thì được nhắc.
- Quy tắc tường lửa nhận địa chỉ MAC làm Nguồn.
- Máy trong LAN/VLAN dò cổng tường lửa bị cấm đường vào tường lửa 15 phút (vẫn giữ DHCP, DNS, Internet).
- Cổng có VLAN hiện lưu lượng của riêng interface, kèm tổng cả cổng.
- Nhật ký tường lửa có ô lọc IP đích.

**Thay đổi**
- Dự phòng hai máy: bỏ mật khẩu chung, hai máy **ghép đôi bằng mã** và khóa riêng (TLS 1.3, cổng 3781 trên đường nối). **Cặp đang chạy phải ghép đôi một lần sau khi cập nhật.**
- Dự phòng hai máy: máy phụ bị sửa thì máy chính dừng chép và báo, không ghi đè âm thầm; bản bị thay được lưu vào lịch sử.
- Dự phòng hai máy: chọn chiều đồng bộ (mặc định một chiều, không lấy gì từ máy phụ); hai chiều thì được giữ của một bên hoặc gộp, chương trình hỏi những gì không tự quyết được.
- Máy chỉ có một WAN ping địa chỉ theo dõi 5 giây một lần (trước: mỗi giây), báo đứt sau 30 giây. Từ 2 WAN vẫn như cũ.
- Quy tắc bị sửa từ ngoài được khôi phục sau khoảng một giây (trước: đến một phút), sự cố ghi rõ chương trình, PID, người dùng nếu còn chạy.
- Sơ đồ thiết bị: hình Internet và tường lửa vẽ mới.
- Tên kiểu cổng Quản lý nói rõ cổng đó được đăng nhập vào tường lửa.

**Sửa lỗi**
- Gỡ AiSense còn sót bảng tường lửa đếm lưu lượng theo thiết bị.
- Cài AiSense lúc Ubuntu đang tự cập nhật nền bị báo "cài gói thất bại": nay bộ cài đợi.
- Bộ cài dùng gói đi kèm trước, không hỏi Internet; lỗi được hiện ra màn hình.
- Bị đăng xuất khi đang ở trang đồ thị thì màn đăng nhập nhấp nháy, không gõ được mật khẩu.
- Plugin phát hiện xâm nhập (Suricata) bật chặn có thể rút ngắn một lệnh cấm đang có (ví dụ 7 ngày còn 15 phút).
- Gỡ AiSense còn để lại cấu hình SSH (kể cả khi chọn xóa hết), dữ liệu plugin và tệp của Unbound.
- Nhập từ pfSense: báo cáo không còn ghi SNMP là "không nhập" khi nó đã được nhập.
- Gỡ AiSense trên máy từng bật SNMP bị dừng giữa chừng.
- Web và ứng dụng có logo Tuya.
- Cài lại sau khi gỡ giữ cấu hình bị lỗi hoặc mất VLAN, bridge, interface thêm: nay đủ card thì giữ nguyên mọi thứ.
- `--purge` xóa cả các bộ cài đặt cũ đã cất sang `.old-*`.
- Máy phụ HA: bản nháp chưa Áp dụng không còn bị mất khi máy chính chép sang.

## 0.22.4 (30/12/2026)

**Bảo mật**
- Từ chối chứng chỉ, khóa OpenVPN có chứa thẻ đóng; một bản sao lưu hay tệp nhập giả mạo có thể chèn thêm cài đặt chạy bằng quyền root.

**Thêm**
- Trang Quy tắc và NAT hiện những gì AiSense tự mở, chặn và chuyển hướng (chỉ xem): không còn cửa nào mở mà bạn không thấy.
- Đăng nhập SSH và lệnh chạy quyền root được ghi thêm vào tệp riêng, ép xuống đĩa ngay.
- Thiết bị không báo tên khi xin địa chỉ (nhiều TV) được hỏi tên trong mạng nội bộ và hiện theo tên đó.
- Bản sao lưu gồm cả tên và loại thiết bị, lệnh chặn và cài đặt Web và ứng dụng (không gồm số liệu đã đếm).
- Web và ứng dụng không đếm các máy chủ DNS.
- Máy dùng DNS riêng vẫn nhận ra được, nhờ tên trang nói ra khi mở kết nối HTTPS (không giải mã gì).
- Chặn có thời hạn (mặc định 1 giờ), hết giờ tự mở.
- Chuông (và email hoặc Telegram) cảnh báo khi một máy gửi đi nhiều bất thường hoặc nối tới rất nhiều địa chỉ không có tên.
- Máy chỉ nối thẳng tới địa chỉ IP thì danh sách hiện các địa chỉ đó.
- Web và ứng dụng gộp thêm tên miền của các hãng, ví dụ cdn-apple.com vào Apple.
- Nhận thiết bị theo cả hãng sản xuất (bảng có sẵn trong Ubuntu), nên đồ Tuya không còn hiện là wlan0.
- Đặt được tên (máy của ai) cho thiết bị ngay từ sơ đồ hoặc danh sách.
- Sơ đồ và danh sách thiết bị có biểu tượng loại máy (máy tính, điện thoại, TV, thiết bị thông minh), sửa lại được.
- Web và ứng dụng có giờ đầu, lần cuối, biểu đồ theo giờ trong ngày, và chặn được một trang hay ứng dụng cho một máy theo giờ.
- Web và ứng dụng cho xem, với từng trang của một máy, tên miền và địa chỉ IP đã nối tới.
- Web và ứng dụng xếp thương hiệu có logo lên trước.
- Trang Web và ứng dụng hiện logo của các thương hiệu quen thuộc.
- Sơ đồ và bảng thiết bị xếp máy dùng nhiều nhất lên trên.
- Tab mới Trạng thái, Giám sát, Web và ứng dụng: mỗi thiết bị dùng web, ứng dụng nào, tốn bao nhiêu dung lượng và thời gian. Mặc định tắt; chỉ lưu tổng theo ngày, trong số ngày bạn chọn.
- Giám sát có tab Thiết bị: sơ đồ chuyển động cho thấy máy nào đang dùng mạng, bảng thiết bị với tốc độ và tổng hôm nay, và 31 ngày qua của từng máy.
- Trước câu hỏi đầu tiên, mỗi người dùng được xem trợ lý AI gửi gì, làm được gì và bấm đồng ý; xem lại được ở trang trợ lý. Không còn gửi địa chỉ có chứa token.
- Trang Giám sát cho biết ổ đĩa đang chứa gì, từng phần, và xóa được gói cập nhật đã tải.
- Trang SSH liệt kê mọi khóa có sẵn trong các tài khoản Ubuntu. Bạn chấp nhận từng khóa bằng tay; từ đó chỉ khóa trong danh sách AiSense được nhận, khóa bị thêm lén sẽ hiện là bị từ chối.
- Cảnh báo (chuông, Tổng quan, thông báo) khi có khóa SSH không do AiSense quản lý; mỗi khóa xóa được khỏi Ubuntu ngay trên trang SSH.

**Thay đổi**
- Kiểm tra SSH còn trả lời nay 10 phút một lần thay vì nửa phút một lần: mỗi lần kiểm tra đều bị ghi xuống đĩa.
- SSH nay là một tab trong Cài đặt chung, không còn là mục riêng ở menu.
- Nhật ký DNS và DHCP nằm trong RAM, ghi xuống đĩa mỗi giờ và khi tắt máy: ổ SSD bị ghi ít đi nhiều.
- Sơ đồ thiết bị: dây chạy từ 1 Kbit/s trở lên (trước: 8 Kbit/s).
- Web và ứng dụng: danh sách của từng thiết bị rõ hơn (tên miền và IP chỉ xem trong Chi tiết); tiêu đề tab trình duyệt ghi đủ trang đang mở.
- Sơ đồ: quả địa cầu xanh xoay và tường lửa có ngọn lửa cháy luôn ở giữa màn hình; viền tường nhấp nháy đỏ khi chuông đang báo.

**Sửa**
- Chạm vào một phút trên biểu đồ tấn công sẽ thấy địa chỉ nào bị cấm trong phút đó, vì sao, và loại gói bị chặn.
- "Xóa mọi log" và xóa gói đã tải nói rõ mất gì trước khi làm.
- Cập nhật Ubuntu từ trang web xong không còn để lại các gói đã tải trên ổ đĩa.
- "Xóa mọi log" xóa cả các tệp log trong /var/log, tệp crash và log riêng của AiSense, không chỉ journal và log tường lửa.
- Tắt SSH xong, trang SSH không còn ẩn mất ô bật lại.

## 0.22.3 (29/12/2026)

**Thêm**
- Cài được trên máy ARM64: một gói chung cho Intel/AMD và ARM 64-bit, cài đặt và cập nhật tự chọn đúng bản. Chưa thử trên máy ARM thật.
- Địa chỉ máy chủ VPN được để trống: dùng tên Dynamic DNS hoặc địa chỉ WAN, không cần có tên miền.
- Rê chuột (hoặc chạm) vào một cột biểu đồ tấn công để biết đang bị tấn công gì.
- Cài đặt chung có ô "Tiết kiệm điện" cho CPU, mặc định tick.
- IPsec cấp được cả địa chỉ IPv6 cho điện thoại và máy tính.
- OpenVPN hỏi thêm được mật khẩu cho từng người dùng, ngoài tệp cấu hình; tường lửa kiểm tra.
- OpenVPN chạy được IPv6 trong cùng một đường hầm, chọn theo từng người như WireGuard.
- Mạng của VPN được điền sẵn một dải không trùng mạng nội bộ nào.
- WireGuard có thêm địa chỉ kết nối qua IPv6, chọn theo từng thiết bị.
- Mạng đã bật DHCP thì hỏi được DNS, và bật máy chủ giờ thì hỏi được giờ, không cần tự mở quy tắc; quy tắc chặn vẫn có hiệu lực.
- Dynamic DNS giữ được cả tên IPv6: tường lửa hoặc một máy chủ trong LAN, địa chỉ tự đổi theo dải của nhà mạng.
- WireGuard chạy được IPv6: chỉ cần chọn địa chỉ tự tạo hoặc lấy từ dải của WAN; mỗi thiết bị chọn cả hai, chỉ IPv4 hoặc chỉ IPv6. Địa chỉ nhập từ pfSense được giữ nguyên.

**Đã sửa**
- Bản tải 0.22.2 thiếu các gói Ubuntu mà AiSense cần nên máy mới chưa có Internet không cài được; nay đã kèm đầy đủ.
- Việc kiểm tra máy chủ SSH còn trả lời không để lại một dòng lỗi trong nhật ký mỗi lần.
- Báo cáo lỗi che cả tên người đăng nhập trang web.
- Nhãn màu đỏ bị xếp dấu chồng lên chữ.
- Thanh có nút Áp dụng bị trôi mất khi cuộn trang; nay luôn nằm trong tầm mắt.
- Cấu hình WireGuard chỉ IPv6 làm điện thoại Android mất luôn IPv4.
- WireGuard lấy địa chỉ từ WAN tưởng nhà mạng cấp /56; nay lấy đúng độ dài thật.
- Dynamic DNS phải chờ tới 5 phút sau khi Áp dụng hoặc đổi IP; nay cập nhật trong vài giây.
- Nhập từ pfSense: nhập lại cùng một file lần thứ hai bị mất interface và quy tắc, quy tắc floating bị nhân đôi; giới hạn kết nối của quy tắc bị bỏ mà không báo.
- Biểu đồ và cảnh báo của Chống tấn công bị mất mỗi khi AiSense khởi động lại hoặc cập nhật.
- Câu hỏi DNS của thiết bị dùng địa chỉ IPv6 nội bộ (fe80) vẫn bị ghi hết xuống đĩa; nay chỉ ghi tên bị chặn.
- Nhập từ pfSense: cổng thành viên của bridge và LAGG được gợi ý card còn trống, đường hầm không còn bị gợi ý card, PPPoE trên VLAN của LAGG nhập được, đường hầm mang IPv6 được báo là không nhập.
- Cổng đã tắt không còn hiện trên menu; bật lại ở mục Gán card mạng.
- Cài không có Internet bị lỗi trên Ubuntu mới: gói kèm theo nay được cài thẳng.
- Bản cài mới từ chối VLAN đặt trên card chưa có vai trò.
- Nhập từ pfSense: hai VLAN trên một card, cổng cha không có IP, quy tắc ping, "không phải" trong quy tắc, NAT 1:1 thiếu IP ảo, LAN có router phía sau bị hiểu là WAN, tên gateway tự động của pfSense trong nhóm, tên phụ của máy trong DNS.
- LAN tắt DHCP vẫn hỏi được DNS.
- Gateway nhà mạng luôn bị báo không trả lời.
- Dải DHCP đổi theo địa chỉ mới của LAN, và trang báo địa chỉ cần mở để giữ thay đổi.
- Trước khi đổi địa chỉ, AiSense từ chối dải mạng cổng khác đang dùng và địa chỉ thiết bị khác đang giữ.
- Nguồn của quy tắc vẫn là "mạng của cổng này" khi chọn cổng khác.
- Gán vai trò cho cổng đang chứa VLAN không còn đổi tên cổng (việc đó làm WAN rớt).

**Thay đổi**
- Báo cáo lỗi gộp các dòng lặp lại thành một kèm số lần; báo cáo về chặn theo danh sách chỉ lấy phần bị danh sách chặn.
- Thiết bị hỏi tên nội bộ không tồn tại (như "unifi") không còn làm đầy nhật ký hệ thống.
- Cố định IP có đủ tên máy, IP và MAC; để trống thì lấy thông tin máy đang dùng.
- Nhật ký tường lửa không ghi vào nhật ký hệ thống nữa mà có file riêng, ghi ổ đĩa ít hơn hẳn. Bao lâu ghi một lần là một ô cài đặt (mặc định 5 giây). Phần đã ghi trước đó được chuyển sang.
- Nhật ký hệ thống chia thành nhiều file nhỏ, ghi ổ đĩa ít hơn hẳn.
- Tường lửa tự đo lưu lượng cho biểu đồ trang chủ: đường liền, mở trang là có ngay.
- Biểu đồ trang Chống tấn công đổi màu theo mức nguy hại của từng phút.
- Thanh ở trang tổng quan Chặn theo danh sách đổi từ xanh sang đỏ theo số lần bị chặn.
- Biểu đồ đường vẽ mượt, nền màu mờ dần; chỗ không có số đo thì để trống.
- Các ô ở trang chủ kéo bằng cách nhấn giữ tiêu đề; bỏ biểu tượng nằm giữa.
- Các nhóm trên menu mặc định thu gọn; mỗi lúc chỉ mở một nhóm, và nhớ nhóm đó.
- Tệp VPN tải về đặt theo tên người dùng hoặc thiết bị.
- Danh sách đang kết nối của WireGuard, OpenVPN và IPsec chuyển sang Trạng thái, VPN; danh sách dài có ô tìm.
- Bảng ARP / NDP hiện tên máy và xếp theo địa chỉ.
- Khung nào ở trang Tổng quan cũng đặt cạnh hoặc dưới khung khác được; chữ dài được cắt gọn thay vì xuống dòng.
- Biểu đồ lưu lượng ở trang Tổng quan giãn theo kích thước khung.
- Trạng thái cổng mạng hiện số đo của module SFP.
- Chỉnh được bề ngang và chiều cao các khung ở trang Tổng quan theo ý mình.
- Card đang chở VLAN vẫn gán được cổng LAN không IP, ví dụ để theo dõi module SFP.
- Danh sách máy đã nhận IP chặn được máy theo địa chỉ MAC hoặc theo IP.
- Các khung ở trang Tổng quan kéo thả đổi chỗ được và tự giãn theo độ rộng.
- Cổng đang tắt không còn hiện ở tab quy tắc, DHCP và các danh sách chọn của quy tắc, NAT.
- Máy bị chặn bị cắt theo địa chỉ MAC chứ không chỉ không được cấp IP; mỗi LAN còn chặn được mọi máy chưa cố định IP, dù tự đặt IP nào.
- Quy tắc và port forward giới hạn được số kết nối: tổng, mỗi địa chỉ, và số mới mỗi phút; nhập được từ pfSense.
- DHCP chặn được địa chỉ MAC chọn trước, hoặc chỉ cấp cho máy đã cố định IP; có nút ở danh sách máy đã nhận IP; nhập được từ pfSense.
- Trang Cập nhật: nút nằm trên danh sách gói, danh sách cuộn được; mỗi nút Kiểm tra ngay chỉ làm mới ô của nó.
- Quy tắc chọn được "tất cả trừ" cho nguồn và đích.
- Cổng đã bật thì hiện ra và có tín hiệu, có IP hay không cũng vậy.
- VLAN mới đặt tên như pfSense: card.số (enp5s0f0.20).
- Cổng giữ nguyên tên của máy (enp1s0, enp5s0f0…); WAN, LAN… chỉ là tên gọi đặt lên trên. Bản cài cũ cũng hiện các tên này.
- Trang trạng thái interface tách IPv4 và IPv6. Trang đó và Tổng quan chỉ hiện cổng đang dùng.
- Lưu lượng theo thiết bị: mỗi máy một dòng (theo địa chỉ MAC), IPv4 và IPv6 tách riêng, danh sách cuộn được và có ô tìm.
- Danh sách máy đã nhận IP: IP đứng trước, xếp theo IP, có ô tìm, cho biết máy còn bật không, giữ tên đã biết, và đặt tên riêng khi cố định IP.
- Thẻ ổ đĩa trên Tổng quan không còn tính phần Linux để dành thành đã dùng, cũng không tính file swap.
- Bảng gateway hiện địa chỉ của nhà mạng khi dùng PPPoE, và ghi rõ dòng nào là IPv4, IPv6.
- Tổng quan cho chọn khung và cổng muốn hiện (nhớ theo trình duyệt).
- Trang cổng mạng hiện nhiệt độ và mức tín hiệu quang của module SFP.
- NAT ra ngoài đi được cả qua cổng mạng nội bộ, để vào modem hay module SFP phía sau.
- Lúc cài chỉ thiết lập WAN và LAN. Cổng chưa thiết lập thì tắt.
- Bộ cài không còn hỏi cập nhật Ubuntu, và cài được khi không có mạng: gói còn thiếu đi kèm theo bộ cài.
- Gỡ AiSense thì hỏi có xóa cấu hình và tài khoản không; cài lại thì hỏi có dùng cấu hình cũ không.

## 0.22.2 (29/12/2026)

**Mới**
- Thống kê ẩn danh: mỗi ngày AiSense gửi cho tác giả một mã ngẫu nhiên và số phiên bản. Máy chủ ghi quốc gia và không lưu địa chỉ IP. **Mặc định bật**, cả khi cập nhật từ bản cũ; tắt ở Cài đặt chung, mục "Thống kê ẩn danh". Trang đó ghi rõ gửi những gì.

## 0.22.1 (28/12/2026)

**Mới**
- SNMP cho phần mềm giám sát; máy phụ HA tự cài gói còn thiếu.
- Trang **Báo lỗi** (Chẩn đoán): chọn phần bị lỗi, AiSense gom nhật ký thành một file (che IP công cộng, MAC, email, tên đăng nhập) để đính kèm vào issue trên GitHub.
- Trang Giới thiệu; giấy phép miễn phí, không mua bán.
- Sửa nút Xóa bị tàng hình ở nhiều trang.
- Cập nhật Ubuntu ngay trên trang Cập nhật, có nhật ký và hướng dẫn việc cần làm sau đó; trình cài hỏi có cập nhật Ubuntu trước không.
- Nhập pfSense: thêm bridge, LAGG, đường hầm GRE/GIF và VLAN chưa gán; bạn chọn card cho từng cổng.
- Outbound NAT: bốn chế độ hiện sẵn kèm mô tả, có nút Lưu riêng, và bảng "Quy tắc tự động" cho biết máy đang đổi địa chỉ thế nào.
- Nhập pfSense: thêm IPsec, OpenVPN (máy chủ và kết nối đi ra) và WireGuard, giữ nguyên khóa nên máy cũ kết nối tiếp. Người dùng không được nhập.
- Nhập pfSense: thêm Wake-on-LAN, UPnP, IGMP proxy, captive portal, máy chủ PPPoE và giới hạn băng thông. Trình nhập thấy cả card trống trong máy.
- VPN WireGuard trên cặp HA: chỉ máy đang làm chủ chạy, nên kết nối không bị kéo sang máy kia.
- HA: kết nối đang mở (xem video, tải tệp) không còn bị đứt khi máy chính bật lại và giành quyền. Máy vừa bật xin máy kia gửi lại mọi kết nối, và chờ 15 giây mới giành quyền.
- HA: máy phụ không còn mất Internet khi WAN có địa chỉ chung; không còn báo nhầm ổ đĩa bị khóa.
- Thanh tiến trình khi cập nhật Ubuntu và AiSense; nhật ký ghi bản mới tải từ đâu. Trang không còn ô nhập máy chủ cập nhật.
- Nút "Thêm thời gian" trong 10 giây cuối khi đang chạy thử cấu hình.
- Trợ lý AI soạn được hầu hết cài đặt: xem bảng cũ → mới, bấm Xem trước để mở đúng trang, rồi tự bấm Áp dụng. Mật khẩu do bạn nhập. AI được cho biết từng trường cần nhập gì.
- Dự phòng hai máy (HA).
- Cập nhật từ trang web, gói có chữ ký, tự quay lại bản cũ khi lỗi.
- Chuông cảnh báo: ổ đĩa, bộ nhớ, nhiệt độ CPU, dịch vụ không khởi động được, máy tắt đột ngột, cập nhật lỗi, dò mật khẩu.
- Tự dọn ổ đĩa: xóa nhật ký cũ mỗi ngày, dọn mạnh khi ổ đầy từ 90%. Bản cài mới giữ nhật ký 30 ngày.
- Nhật ký cập nhật, nhật ký cài plugin, nhật ký lỗi phần cứng (tab Máy); hiện dung lượng nhật ký.
- Biểu tượng khởi động lại, dừng, cài đặt, nhật ký ở đầu mỗi trang.
- Lưu lượng theo thiết bị, chứng chỉ Let's Encrypt, UPS (NUT), plugin Suricata.

**Sửa**
- Trợ lý AI tạo được mạng mới (VLAN, LAN, WAN, Wi-Fi), nhìn thấy card chưa dùng, dùng được lịch tạo trong cùng đề xuất; đề xuất đọc dễ hơn.
- Nút **Xem** của cảnh báo quy tắc bị sửa hoặc cấu hình hỏng mở nhầm trang Tổng quan thay vì trang Kiểm tra quy tắc.
- Việc xoay nhật ký hằng ngày không còn lỗi trên máy cài plugin OSPF & BGP mà không có `rsyslog`.
- Chữ rõ hơn: LAGG dùng LACP là gộp băng thông; trang dự phòng gọi là tường lửa thay vì máy.
- HA có địa chỉ chung ở WAN: máy phụ không còn mất Internet.
- Không còn báo nhầm ổ đĩa bị khóa, hay lỗi ổ đĩa vì ổ mềm/CD trống.
- Cổng mạng chưa cấu hình không còn tự xin địa chỉ IP khi cắm dây.
- Không còn báo nhầm "Kernel không có driver WireGuard/PPPoE".
- Bật dịch vụ từ bản nháp (trợ lý, khôi phục, nhập pfSense): bấm Áp dụng sẽ hỏi cài gói còn thiếu; trước đây dịch vụ không chạy.
- Quy tắc chặn do trợ lý đề xuất được đặt lên đầu; trước đây nằm sau quy tắc cho phép tất cả nên không có tác dụng.
- Không còn cho đặt hai interface trùng lớp mạng; cảnh báo khi WAN nhận địa chỉ trùng lớp mạng LAN.
- Cập nhật danh sách chặn khởi động lại DHCP/DNS một lần thay vì nhiều lần.
- Nhật ký bị giữ trong RAM sau khi ổ đầy nay tự ghi lại xuống đĩa.
- Cài gói lỗi thì giữ nguyên lỗi thật của `apt`.
- Plugin ntopng ghi đĩa ít hơn nhiều.
- Mất Internet thì báo bằng câu dễ hiểu thay vì lỗi kỹ thuật.

**Lưu ý khi nâng cấp**
- Máy chạy 0.22.0 phải cài tay một lần; sau đó mới cập nhật được từ trang web.
- Máy nâng cấp giữ nguyên cài đặt nhật ký; muốn giữ 30 ngày thì tự đặt.

**Thử nghiệm**
- Let's Encrypt và UPS đã thử trên máy ảo.
