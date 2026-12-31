#!/usr/bin/env bash
# Installs AiSense on Ubuntu. Extra arguments go to "aisense setup", e.g.
#   sudo ./install.sh                 ask everything; on an installed machine: upgrade
#   sudo ./install.sh --auto --yes    no questions
#   sudo ./install.sh --lang vi       messages in Vietnamese
set -Eeuo pipefail
# A step that fails never ends this script without saying which one.
trap 'code=$?; echo "Error: install.sh stopped at line $LINENO (code $code): $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")"

# --lang vi shows messages in Vietnamese. English is the default.
args=()
while [ $# -gt 0 ]; do
    case "$1" in
    --lang) export AISENSE_LANG="${2:-}"; shift ;;
    --lang=*) export AISENSE_LANG="${1#*=}" ;;
    *) args+=("$1") ;;
    esac
    [ $# -gt 0 ] && shift
done
set -- ${args[@]+"${args[@]}"}
case "${AISENSE_LANG:-en}" in en|vi) ;; *) echo "Error: --lang must be en or vi" >&2; exit 1 ;; esac

# One package for every processor: the program made for this system takes the
# name aisense.
if [ "$(uname -m)" = aarch64 ] && [ -f aisense.arm64 ]; then mv -f aisense.arm64 aisense; fi

# Looked at first: a package made for another processor does not even start, and
# nothing may be touched then. In English only: translating needs the program.
if ! ./aisense version >/dev/null 2>&1; then
    echo "Error: this package does not run on this machine. Its processor is $(uname -m); AiSense runs on 64-bit Intel/AMD (x86-64) and 64-bit ARM (ARM64)." >&2
    exit 1
fi

# t translates its text; {0} is the second argument.
t() { local s; s=$(./aisense translate "$1"); echo "${s//\{0\}/${2:-}}"; }
die() { echo "$(t "Error"): $*" >&2; exit 1; }

[ "$(id -u)" = 0 ] || die "$(t "run this with sudo")"
. /etc/os-release
[ "${ID:-}" = ubuntu ] || die "$(t "only Ubuntu is supported")"
command -v netplan >/dev/null || die "$(t "netplan is required (it comes with Ubuntu Server)")"
if command -v ufw >/dev/null && ufw status | grep -q '^Status: active'; then
    die "$(t "ufw is on and would conflict. Turn it off first: sudo ufw disable")"
fi

# An installed machine is upgraded on trial: update.sh keeps the version that
# runs, installs by calling this script again, and goes back if it goes wrong.
upgrade=
if [ -e /etc/aisense/config.json ] && [ -x /usr/local/sbin/aisense ]; then
    upgrade=1
    for a in "$@"; do [ "$a" = --yes ] || upgrade=; done
fi
if [ -n "$upgrade" ] && [ -z "${AISENSE_ON_TRIAL:-}" ]; then
    t "AiSense is already set up here: upgrading it. The version that runs now is kept, and comes back if this one does not work."
    exec sh ./update.sh apply "$PWD" "$@"
fi

# Settings left by an earlier installation that was removed.
if [ -e /etc/aisense/config.json ] && [ ! -x /usr/local/sbin/aisense ]; then
    case " $* " in
    *" --yes "*) ;;
    *)  read -r -p "$(t "Settings of an earlier installation were found, with its accounts and passwords. Use them again?") [Y/n] " answer || answer=
        case "${answer,,}" in
        ''|c|co|y|yes) ;;
        *)  aside=$(date +%Y%m%d-%H%M%S)
            for d in /etc/aisense /var/lib/aisense /var/lib/aisense-plugins; do
                [ ! -e "$d" ] || mv "$d" "$d.old-$aside"
            done
            t "The earlier settings were moved aside, to /etc/aisense.old-{0}. This is a new installation." "$aside" ;;
        esac ;;
    esac
fi

echo "== $(t "Checking network cards")"
./aisense nics || die "$(t "this machine cannot run AiSense yet; nothing was changed")"

echo "== $(t "Checking system packages")"
missing=$(./aisense check --missing)
if [ -n "$missing" ]; then
    t "AiSense needs these packages, or newer versions of them, from the official Ubuntu archive:"
    echo "$missing" | sed 's/^/  - /'
    case " $* " in
    *" --yes "*) ;;
    *)  read -r -p "$(t "Install or update these packages?") [Y/n] " answer || answer=n # nobody there to answer: no
        case "${answer,,}" in ''|c|co|y|yes) ;; *) die "$(t "AiSense cannot be installed without these packages; nothing was changed")" ;; esac ;;
    esac
    # A new Ubuntu installs its security fixes by itself soon after it starts,
    # and nothing else can be installed meanwhile: wait for it, up to 30 minutes.
    said=
    for _ in $(seq 360); do
        [ -n "$(./aisense check --apt-busy)" ] ||
            systemctl is-active apt-daily.service apt-daily-upgrade.service 2>/dev/null | grep -q '^activating' || break
        [ -n "$said" ] || t "Ubuntu is installing updates of its own. Waiting for it to finish; this can take some minutes..."
        said=1
        sleep 5
    done
    # AiSense may have paused updates of them, see internal/rescue. This version
    # asks for newer ones, so the pause ends here.
    # shellcheck disable=SC2086
    held=$(apt-mark showhold $missing)
    # shellcheck disable=SC2086
    [ -z "$held" ] || apt-mark unhold $held
fi
# Placed before dnsmasq is installed so its default instance does not grab port 53.
install -d -m 755 /etc/dnsmasq.d /etc/systemd/resolved.conf.d
[ -e /etc/dnsmasq.d/aisense.conf ] ||
    printf 'bind-dynamic\nexcept-interface=lo\ninterface=aisense-none\n' > /etc/dnsmasq.d/aisense.conf
if [ -n "$missing" ]; then
    # The packages that come with AiSense are used first, and the Internet is
    # not asked: a firewall is often installed where there is none yet. Only
    # what this machine lacks or has older: nothing is downgraded.
    done_=
    debs=()
    for f in packages/*_all.deb packages/*_"$(dpkg --print-architecture)".deb; do
        [ -e "$f" ] || continue
        have=$(dpkg-query -W -f '${Version}' "$(dpkg-deb -f "$f" Package)" 2>/dev/null) || have=
        [ -n "$have" ] && dpkg --compare-versions "$have" ge "$(dpkg-deb -f "$f" Version)" || debs+=("$f")
    done
    if [ ${#debs[@]} -gt 0 ]; then
        t "Installing the packages that come with AiSense..."
        # dpkg takes the files as they are; apt would look for the same
        # versions in the archive and try to download them.
        if DEBIAN_FRONTEND=noninteractive dpkg -i "${debs[@]}" && ./aisense check >/dev/null 2>&1; then
            done_=1
        fi
    fi
    if [ -z "$done_" ]; then
        t "The packages that come with AiSense are not enough for this machine: getting them from Ubuntu."
        why="$(t "the packages could not be downloaded; the reason is in the lines above. Check the Internet connection and the free space. Nothing was changed")"
        # What went wrong is shown: no network, no space and a locked system
        # look alike otherwise.
        said=$(apt-get update -qq 2>&1) || true
        [ -z "$said" ] || echo "$said" >&2
        DEBIAN_FRONTEND=noninteractive apt-get -f install -y -q -o DPkg::Lock::Timeout=600 || die "$why"
        # shellcheck disable=SC2086
        ./aisense check --available >/dev/null && apt-get install -y -q -o DPkg::Lock::Timeout=600 --download-only $missing || die "$why"
        for p in $missing; do
            apt-cache show "$p" 2>/dev/null | grep -q '^Origin: Ubuntu' || die "$(t "package {0} is not in the Ubuntu archive; nothing was changed" "$p")"
        done
        # shellcheck disable=SC2086
        DEBIAN_FRONTEND=noninteractive apt-get install -y -q -o DPkg::Lock::Timeout=600 $missing || die "$(t "installing packages failed; the reason is in the lines above. Network cards and firewall were not changed")"
    fi
fi
./aisense check || die "$(t "components are still missing; network cards and firewall were not changed")"
# The log rotation file of frr (plugin OSPF & BGP) names the user of rsyslog.
# Without that user logrotate ends with an error every day.
if [ -e /etc/logrotate.d/frr ] && ! getent passwd syslog >/dev/null; then
    useradd --system --no-create-home --shell /usr/sbin/nologin syslog
fi

# Keep "apt autoremove" from taking away something AiSense depends on.
./aisense check --packages | xargs apt-mark manual >/dev/null
grep -q '^DNSMASQ_EXCEPT=' /etc/default/dnsmasq 2>/dev/null || echo 'DNSMASQ_EXCEPT="lo"' >> /etc/default/dnsmasq

# Put in place in one step: a power cut never leaves half a program.
place() { cp "$2" "$3.new" && chmod "$1" "$3.new" && sync "$3.new" && mv "$3.new" "$3"; }
install -d -m 755 /usr/local/lib/aisense
place 755 aisense /usr/local/sbin/aisense
place 755 update.sh /usr/local/lib/aisense/update.sh
# A machine that has its configuration is only upgraded: assigning the cards
# again is what "aisense setup" or the card options are for.
if [ -n "$upgrade" ]; then
    t "Cards and configuration stay as they are."
else
    echo "== $(t "Assigning cards and writing the configuration")"
    /usr/local/sbin/aisense setup "$@"
fi

if [ ! -e /etc/aisense/aisense.env ]; then
    install -m 600 /dev/null /etc/aisense/aisense.env
    echo '# Settings for the service, e.g. AISENSE_MODEL. Enter the Claude API key on the web page: it is stored encrypted.' > /etc/aisense/aisense.env
fi
cat > /etc/sysctl.d/90-aisense.conf <<'S'
# Packets are shared out over all cores; the default queue (1000) overflows in bursts.
net.core.netdev_max_backlog = 8192
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1
# Tell neighbours at once when a card gets another MAC address.
net.ipv4.conf.all.arp_notify = 1
net.ipv4.conf.all.accept_redirects = 0
net.ipv4.conf.default.accept_redirects = 0
net.ipv6.conf.all.accept_redirects = 0
net.ipv4.conf.all.send_redirects = 0
# No limit on "destination unreachable": what is refused must hear it at once,
# or programs sit waiting. The other ICMP errors stay limited.
net.ipv4.icmp_ratemask = 6160
net.ipv6.icmp.ratemask = 0,3-127
S
install -m 644 aisense.service aisense-firewall.service aisense-pppoe.service aisense-pppoed.service aisense-ha.service aisense-ha-sync.service aisense-wifi.service aisense-web.service aisense-upnp.service aisense-snmp.service aisense-igmp.service aisense-ups.service aisense-openvpn.service aisense-ipsec.service aisense-unbound.service aisense-openvpn-client@.service aisense-plugin-*@.service /etc/systemd/system/
install -d -m 755 /var/lib/aisense-plugins /etc/sysusers.d
install -m 644 aisense-sysusers.conf /etc/sysusers.d/aisense.conf
systemd-sysusers /etc/sysusers.d/aisense.conf
[ ! -d /etc/needrestart/conf.d ] || install -m 644 aisense-needrestart.conf /etc/needrestart/conf.d/aisense.conf
nft -c -f /var/lib/aisense/ruleset.nft
systemctl daemon-reload
systemctl enable -q systemd-networkd aisense-firewall aisense aisense-web aisense-pppoe dnsmasq
# This machine's own key, which protects the key AiSense encrypts passwords with.
systemd-creds setup >/dev/null
# udev also runs from the initramfs, so it needs the card names too.
command -v update-initramfs >/dev/null && update-initramfs -u

echo
if [ -n "$upgrade" ]; then
    systemctl restart aisense aisense-web
    t "Upgraded. Restart the machine when it suits you: sudo reboot"
    exit 0
fi
t "Installed. Reboot to turn on the firewall: sudo reboot"
/usr/local/sbin/aisense access
