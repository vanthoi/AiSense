# Suricata

Intrusion detection with [Suricata](https://suricata.io/) and the free
[Emerging Threats Open](https://rules.emergingthreats.net/) rules, both from
Ubuntu's packages.

- **IDS** (default): it listens to a copy of the traffic and warns. Nothing in
  the way, so the network is as fast as without it.
- **IPS** (off until you tick it): packets that the firewall lets through wait
  for Suricata, and those matching a rule marked to drop do not pass.
  - *IPS inspects*: **whole connection** (default) or **start of each
    connection**. With the start only, about the first megabyte of a TCP
    connection is inspected and the rest goes straight through: downloads and
    video are nearly as fast as without IPS, but malware deep in a large file,
    or a command sent late on a connection kept open, is not seen.
  - *malware* drops only rules about infections; *malware and attacks* also
    exploits, attack answers and phishing.
  - The network is slower, most on 2.5 and 10 GbE lines. On an 8-core virtual
    machine (one connection / eight): without IPS 1.1 / 1 Gbit/s, whole 0.3 /
    0.45, start only 0.75 / 0.95. Try your speed after
    turning it on.
  - While Suricata is starting, and when it stops or cannot keep up, packets
    pass unchecked: the network is not cut. A hang is noticed within about ten
    seconds; until then connections wait.
  - A rule can be wrong. When a site or game stops working, look for
    "Dropped" on the plugin's page, or turn IPS off.
  - It covers what passes through the firewall on the chosen cards (LAN by
    default), not what is sent to the firewall itself. Encrypted content
    (HTTPS) is not read.
  - While on, the plugin also gets the right to change the network of this
    machine; IPS needs that. Needs AiSense 0.22.7.
- It warns. Blocking is **off** until you turn it on in its settings; then the
  attacking address of the Internet is blocked (you set the minutes; 1 hour and
  15 minutes by default, longer when it comes back, never for good). Your own networks,
  WAN address, gateway and name servers are never blocked: AiSense refuses that.
- It can cut a device of yours that shows signs of malware off the Internet for
  15 minutes to 1 hour (off by default); trusted addresses never.
- Install it on the Plugins page of AiSense, then open Services, Suricata.
- It watches the LAN cards unless you choose others in its settings.
- Rules are fetched at the first start and renewed once a day.
- It needs about 1 GB of free RAM or more. Do not install it on a small machine.

It runs without root: it may capture packets and use the network (to fetch rules).

Tiếng Việt:
- **IDS** (mặc định): nghe bản sao lưu lượng và cảnh báo, mạng không chậm đi.
- **IPS** (bật trong cài đặt): gói được tường lửa cho qua phải chờ Suricata xét,
  khớp quy tắc chặn thì không đi qua. Mạng chậm hơn nhiều (đo trên máy ảo 8 nhân, 1 / 8 kết nối: tắt IPS 1,1 / 1 Gbit/s; toàn bộ 0,3 / 0,45; phần đầu 0,75 / 0,95), nhất là đường 2.5G và
  10G. Suricata đang khởi động, dừng hay quá tải thì gói đi qua không kiểm tra;
  nếu bị treo thì sau khoảng 10 giây mới nhận ra, lúc đó kết nối phải chờ.
  Quy tắc có thể nhầm: web hay game lỗi thì tìm dòng "Đã chặn" trên trang plugin
  hoặc tắt IPS. Chọn **toàn bộ kết nối** (mặc định) hoặc **phần đầu mỗi kết nối**: chỉ xét
  khoảng 1 MB đầu, phần sau đi thẳng, tải file và xem phim nhanh gần như khi tắt
  IPS, nhưng mã độc nằm sâu trong file lớn hay lệnh gửi muộn sẽ lọt.
  Chỉ xét lưu lượng đi xuyên qua tường lửa, không đọc được nội
  dung HTTPS. Khi bật, plugin có thêm quyền thay đổi mạng của máy.
- Chặn địa chỉ và cách ly máy cũng mặc định tắt. Cần trống khoảng 1 GB RAM.
