# Suricata

Intrusion detection with [Suricata](https://suricata.io/) and the free
[Emerging Threats Open](https://rules.emergingthreats.net/) rules, both from
Ubuntu's packages.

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

Tiếng Việt: cảnh báo; chặn chỉ khi bạn bật; cần trống khoảng 1 GB RAM trở lên.
