# mDNS reflector

Repeats mDNS (Bonjour, "`.local`", AirPlay, Chromecast, printer discovery)
between the cards or VLANs you choose.

- Choose at least two cards in the settings. By default all `lan*` cards.
- **Finding is not reaching.** Firewall rules still decide who may connect: allow
  what is needed, for example from the home VLAN to the printer.
- IPv4 only. Answers too large for one packet are not repeated.
- No package and no firewall rule: it reads and writes mDNS frames directly
  (permission `capture`).

Tiếng Việt: phát lại mDNS giữa các card/VLAN để thấy máy in, TV, loa ở mạng khác.
Chọn ít nhất hai card. Thấy được chưa chắc nối được: rule tường lửa vẫn quyết định.
