#!/usr/bin/env bash
# update.sh: a version that does not work must give way to the one before it.
# Everything runs in a folder that stands in for the machine.
set -u
cd "$(dirname "$0")/.."
SCRIPT=$PWD/deploy/update.sh
W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
mkdir "$W/bin"
fails=0
ok() { if "${@:2}" >/dev/null 2>&1; then echo "ok    $1"; else echo "FAIL  $1"; fails=$((fails+1)); fi; }

cat >"$W/bin/systemctl" <<S
#!/bin/sh
case "\$1" in
is-active) [ ! -e $W/dead-\$3 ] ;;
show) if [ -e $W/looping ]; then echo x >>$W/loops; wc -l <$W/loops; else echo 0; fi ;;
*) echo "\$*" >>$W/calls ;;
esac
S
printf '#!/bin/sh\n[ ! -e %s/norules ]\n' "$W" >"$W/bin/nft"
printf '#!/bin/sh\n[ -e %s/noroute ] || echo "default via 10.0.0.1"\n' "$W" >"$W/bin/ip"
chmod +x "$W/bin/"*
export PATH="$W/bin:$PATH" AISENSE_WAIT=5 AISENSE_STEADY=1 AISENSE_STEP=0.3

program() { # file version [health exit code]
    printf '#!/bin/sh\ncase "$1" in version) echo %s;; health) exit %s;; esac\n' "$2" "${3:-0}" >"$1"
    chmod +x "$1"
}

# A machine running 1.0.0 and a package of 2.0.0; $1 is what its installer does besides.
machine() {
    rm -rf "$W/r" "$W/pkg" "$W"/dead-* "$W/looping" "$W/loops" "$W/norules" "$W/noroute" "$W/calls"
    R=$W/r; export AISENSE_ROOT=$R
    mkdir -p "$R/usr/local/sbin" "$R/usr/local/lib/aisense" "$R/etc/aisense" "$R/etc/systemd/system" "$R/var/lib/aisense/lists" "$W/pkg"
    program "$R/usr/local/sbin/aisense" 1.0.0
    echo old-config >"$R/etc/aisense/config.json"
    echo old-unit >"$R/etc/systemd/system/aisense.service"
    echo old-users >"$R/var/lib/aisense/users.json"
    echo a-list >"$R/var/lib/aisense/lists/a"
    program "$W/pkg/aisense" 2.0.0
    cat >"$W/pkg/install.sh" <<S
#!/bin/sh
cp $W/pkg/aisense $R/usr/local/sbin/aisense
echo new-config >$R/etc/aisense/config.json
echo new-unit >$R/etc/systemd/system/aisense.service
echo new-users >$R/var/lib/aisense/users.json
$1
S
    chmod +x "$W/pkg/install.sh"
}
is() { [ "$(cat "$R/$2" 2>/dev/null)" = "$1" ]; }
back() { [ "$("$R/usr/local/sbin/aisense" version)" = 1.0.0 ] && is old-config etc/aisense/config.json &&
    is old-unit etc/systemd/system/aisense.service && is old-users var/lib/aisense/users.json && [ ! -e "$R/var/lib/aisense/previous/pending" ]; }
said() { grep -q "$1" "$R/var/lib/aisense/update-result.json"; }
apply() { sh "$SCRIPT" apply "$W/pkg" --yes; }

echo "-- updates"
machine ""; mkdir -p "$R/var/lib/aisense/update"; cp -r "$W/pkg" "$R/var/lib/aisense/update/p"
ok "a downloaded package goes after use"  sh -c "sh $SCRIPT apply $R/var/lib/aisense/update/p --yes && [ ! -e $R/var/lib/aisense/update ]"
machine ""
ok "one unpacked by hand stays"           sh -c "sh $SCRIPT apply $W/pkg --yes && [ -f $W/pkg/install.sh ]"
links() { grep -c 'try-restart aisense-pppoe' "$W/calls" 2>/dev/null; }
linked() { printf '#!/bin/sh\ncase "$1$2" in version) echo %s;; version--pppoe) echo pppoe:%s;; esac\n' "$2" "$3" >"$1"; chmod +x "$1"; }
machine ""; linked "$R/usr/local/sbin/aisense" 1.0.0 aaa; linked "$W/pkg/aisense" 2.0.0 aaa
ok "the same PPPoE code: it is not cut"    sh -c "sh $SCRIPT apply $W/pkg --yes && ! grep -q 'try-restart aisense-pppoe' $W/calls"
machine ""; linked "$R/usr/local/sbin/aisense" 1.0.0 aaa; linked "$W/pkg/aisense" 2.0.0 bbb
ok "asked for on the page: started again" sh -c ": > $W/calls && AISENSE_PPPOE_RESTART=1 sh $SCRIPT apply $W/pkg --yes && grep -q 'try-restart aisense-pppoe' $W/calls"
ok "other PPPoE code: started again"       sh -c "sh $SCRIPT apply $W/pkg --yes && grep -q 'try-restart aisense-pppoed' $W/calls"
machine ""
ok "a version that works stays"            apply
ok "  and it is the new one"               is new-config etc/aisense/config.json
ok "  the result says so"                  said '"ok":true,"from":"1.0.0","to":"2.0.0"'
ok "  the old one is kept"                 sh -c "[ \$($R/var/lib/aisense/previous/aisense version) = 1.0.0 ]"
ok "  downloaded lists are not copied"     sh -c "! tar -tf $R/var/lib/aisense/previous/files.tar | grep lists/"
ok "going back by hand"                    sh "$SCRIPT" rollback
ok "  everything is as before"             back

for case in \
    "the service does not run|touch $W/dead-aisense" \
    "the web page does not run|touch $W/dead-aisense-web" \
    "the firewall rules are missing|touch $W/norules" \
    "the way to the Internet is gone|touch $W/noroute" \
    "a service keeps starting again|touch $W/looping" \
    "a connection service does not run|touch $W/dead-aisense-pppoe" \
    "the installation failed|exit 3"; do
    why=${case%%|*}
    machine "${case#*|}"
    ok "$why: refused"                     sh -c "! sh $SCRIPT apply $W/pkg --yes"
    ok "  the old version is back"         back
    ok "  and the reason is told"          said "$why"
done

machine ""; program "$W/pkg/aisense" 2.0.0 1
ok "a page that does not answer: refused"  sh -c "! sh $SCRIPT apply $W/pkg --yes"
ok "  the old version is back"             back
machine ""; printf 'broken' >"$W/pkg/aisense"
ok "a program that does not start: refused" sh -c "! sh $SCRIPT apply $W/pkg --yes"
ok "  nothing was touched"                 back

echo "-- a machine that stops in the middle"
machine "kill -9 \$PPID; sleep 1"
sh "$SCRIPT" apply "$W/pkg" --yes >/dev/null 2>&1
sleep 1.5
ok "half done is left behind"              is new-config etc/aisense/config.json
ok "not undone while an update runs"       sh -c "sh $SCRIPT recover && grep -q new-config $R/etc/aisense/config.json"
rm -rf "$R/run/aisense-update.running" # /run is empty after a restart
ok "undone at the next start"              sh "$SCRIPT" recover
ok "  everything is as before"             back
ok "  and the reason is told"              said "the machine restarted"
ok "nothing more to undo"                  sh "$SCRIPT" recover

[ "$fails" = 0 ] && echo "All update checks passed" || { echo "$fails update checks failed"; exit 1; }
