#!/usr/bin/env bash
# Removes AiSense and restores the previous netplan files. Settings, accounts
# and logs are kept unless you say otherwise:
#   sudo ./uninstall.sh            asks
#   sudo ./uninstall.sh --purge    removes them too
#   sudo ./uninstall.sh --keep     keeps them without asking
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "Error: run this with sudo" >&2; exit 1; }
t() { local s; s=$(/usr/local/sbin/aisense translate "$1" 2>/dev/null) || s=$1; echo "${s:-$1}"; }
purge=
case "${1:-}" in
--purge) purge=1 ;;
--keep) ;;
"") read -r -p "$(t "Also delete all AiSense settings, accounts, passwords and logs? They cannot be brought back.") [y/N] " answer || answer=n
    case "${answer,,}" in y|yes|c|co) purge=1 ;; esac ;;
*) echo "Usage: uninstall.sh [--purge|--keep]" >&2; exit 1 ;;
esac
# Said now, while the program that translates is still there.
sshsaid=$(t "SSH is as Ubuntu had it again. The keys that AiSense accepted are now in ~/.ssh/authorized_keys of each user; a file that stood there before is beside it, with .before-uninstall. Check that you can sign in before you close this session.")
kept=$(t "AiSense was removed. Its settings are still in /etc/aisense and /var/lib/aisense, and plugins in /var/lib/aisense-plugins. Please reboot.")
gone=$(t "AiSense was removed, with its settings, accounts and logs. Please reboot.")
systemctl stop 'aisense-plugin-*' 2>/dev/null || true
# Sources of packages that plugins added.
rm -f /etc/apt/sources.list.d/aisense-plugin-*.sources /etc/apt/preferences.d/aisense-plugin-* /etc/apt/keyrings/aisense-plugin-*
systemctl disable --now aisense-web aisense aisense-pppoe aisense-wifi aisense-upnp aisense-snmp aisense-igmp aisense-ipsec aisense-unbound aisense-openvpn aisense-pppoed aisense-ha aisense-ha-sync 'aisense-openvpn-client@*' aisense-firewall 2>/dev/null || true
nft delete table inet aisense 2>/dev/null || true
nft delete table inet aisense_block 2>/dev/null || true
nft delete table inet aisense_count 2>/dev/null || true
nft delete table inet aisense_upnp 2>/dev/null || true
nft delete table inet aisense_sites 2>/dev/null || true
nft delete table inet aisense_apps 2>/dev/null || true
nft delete table inet aisense_acct 2>/dev/null || true
# Bandwidth limits and their helper cards.
for d in $(ip -o link show type ifb | awk -F': ' '{print $2}' | cut -d@ -f1 | grep '^as-' || true); do
    for c in $(ip -o link show | awk -F': ' '{print $2}' | cut -d@ -f1); do
        if tc filter show dev "$c" parent ffff: 2>/dev/null | grep -qw "$d"; then
            tc qdisc del dev "$c" ingress || true
            tc qdisc del dev "$c" root 2>/dev/null || true
        fi
    done
    ip link del "$d"
done
# Ubuntu's time servers, set aside while others were in use.
f=/etc/chrony/sources.d/ubuntu-ntp-pools.sources
[ ! -e $f.off ] || mv $f.off $f
for f in -4 -6; do # ways to several WANs, see internal/gateway
    ip $f -o rule show 2>/dev/null | awk -F: '$1 >= 1000 && $1 < 1400 {print $1}' | while read -r p; do ip $f rule del pref "$p" || true; done
    for t in $(seq 100 192); do ip $f route flush table "$t" 2>/dev/null || true; done
done
ip link del dev vpn0 type wireguard 2>/dev/null || true
rm -f /etc/systemd/system/aisense-plugin-*@.service /etc/systemd/system/aisense-pppoe.service /etc/systemd/system/aisense-pppoed.service /etc/systemd/system/aisense-ha.service /etc/systemd/system/aisense-ha-sync.service /etc/systemd/system/aisense-wifi.service /etc/systemd/system/aisense-upnp.service /etc/systemd/system/aisense-snmp.service /etc/systemd/system/aisense-igmp.service /etc/systemd/system/aisense-ups.service /etc/systemd/system/aisense-openvpn.service /etc/systemd/system/aisense-ipsec.service /etc/systemd/system/aisense-unbound.service /etc/systemd/system/aisense-openvpn-client@.service /etc/systemd/system/aisense-web.service /etc/sysusers.d/aisense.conf /etc/needrestart/conf.d/aisense.conf /etc/systemd/system/aisense.service /etc/systemd/system/aisense-firewall.service \
    /etc/systemd/network/10-aisense-*.link /etc/systemd/network/10-aisense-*.network /etc/systemd/network/90-aisense-idle.network /etc/systemd/network/89-aisense-up.network /etc/systemd/network/10-netplan-*.network.d/aisense.conf /etc/systemd/network/10-netplan-*.netdev.d/aisense.conf /etc/sysctl.d/90-aisense.conf /etc/issue.d/aisense.issue \
    /etc/dnsmasq.d/aisense.conf /var/lib/aisense-dns/block.servers /etc/chrony/conf.d/aisense.conf /etc/chrony/sources.d/aisense.sources /etc/systemd/resolved.conf.d/aisense.conf /etc/systemd/journald.conf.d/aisense.conf /etc/netplan/90-aisense.yaml /etc/apt/apt.conf.d/52aisense-unattended \
    /etc/cloud/cloud.cfg.d/99-aisense-network.cfg /usr/local/sbin/aisense
rm -rf /usr/local/lib/aisense
rm -f /etc/unbound/aisense.conf
# SSH. The keys go back to the users first, or nobody could sign in with one.
# Where AiSense's list was the only one, it takes the place of the old file, so
# that a key taken off the list does not come back to life.
conf=/etc/ssh/sshd_config.d/00-aisense.conf
ssh_done=
if [ -e "$conf" ] || [ -d /etc/ssh/aisense ]; then
    only=
    ! grep -qx 'AuthorizedKeysFile /etc/ssh/aisense/%u' "$conf" 2>/dev/null || only=1
    for f in /etc/ssh/aisense/*; do
        [ -f "$f" ] || continue
        u=${f##*/}
        home=$(getent passwd "$u" | cut -d: -f6) && [ -d "$home" ] || continue
        # As that user: a link they made in their own folder leads nowhere else.
        runuser -u "$u" -- sh -ec '
            umask 077; mkdir -p "$1/.ssh"; a=$1/.ssh/authorized_keys
            [ -z "$2" ] || [ ! -e "$a" ] || mv "$a" "$a.before-uninstall"
            { [ ! -e "$a" ] || cat "$a"; echo; cat; } | awk "NF && !seen[\$0]++" >"$a.new"
            mv "$a.new" "$a"' sh "$home" "$only" <"$f"
    done
    rm -f "$conf"
    rm -rf /etc/ssh/aisense
    systemctl reload ssh 2>/dev/null || true
    ssh_done=1
fi
if compgen -G '/var/lib/aisense/netplan-backup/*.yaml' >/dev/null; then
    cp -p /var/lib/aisense/netplan-backup/*.yaml /etc/netplan/
fi
systemctl reload systemd-resolved 2>/dev/null || true
systemctl disable --now dnsmasq 2>/dev/null || true
systemctl daemon-reload
userdel aisense-web 2>/dev/null || true
command -v update-initramfs >/dev/null && update-initramfs -u
if [ -n "$purge" ]; then
    rm -rf /etc/aisense /var/lib/aisense /var/lib/aisense-* /var/lib/private/aisense-* /var/log/aisense /etc/aisense.old-* /var/lib/aisense.old-*
    echo "$gone"
else
    echo "$kept"
fi
[ -z "$ssh_done" ] || echo "$sshsaid"
