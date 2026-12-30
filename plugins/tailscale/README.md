# Tailscale

Reach your network from anywhere without opening a port, also behind CGNAT.
Needs a Tailscale account. Tailscale's packages come from Tailscale's own source
(you are asked before it is added).

1. Install, open **VPN → Tailscale**, press **Sign in to Tailscale**.
2. In the Tailscale admin console approve the shared networks (and exit node),
   and choose **Disable key expiry** for this machine.
3. Settings: whether tailnet devices may manage the firewall, reach the local
   networks, or use it as exit node.

AiSense's firewall lets `tailscale0` through only as these settings say.

Tiếng Việt: vào mạng nhà từ xa không cần mở cổng. Cần tài khoản Tailscale;
đăng nhập ở **VPN → Tailscale**, rồi duyệt mạng chia sẻ trong trang quản trị.
