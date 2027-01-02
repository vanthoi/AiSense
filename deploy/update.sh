#!/bin/sh
# Installs a new version of AiSense on trial, and goes back to the one that ran
# when the new one does not work. It is a script of its own so that going back
# never depends on the program that has just arrived.
#
#   update.sh apply DIR [args]  install the package unpacked in DIR; args go to its install.sh
#   update.sh recover           at boot: go back from an update that did not finish
#   update.sh rollback          go back to the version that was kept
#   update.sh save              keep the installed version

R=${AISENSE_ROOT:-} # another root, for the tests
BIN=$R/usr/local/sbin/aisense
STATE=$R/var/lib/aisense
KEEP=$STATE/previous
RESULT=$STATE/update-result.json
LOG=$STATE/update.log
RUNNING=$R/run/aisense-update.running
WAIT=${AISENSE_WAIT:-240}    # seconds the new version has to become steady
STEADY=${AISENSE_STEADY:-60} # seconds it has to stay well
STEP=${AISENSE_STEP:-5}
# The parts that are this program: they run the old one until started again.
OTHERS="aisense-pppoe aisense-pppoed"

say() { echo "$(date '+%F %T') $*" | tee -a "$LOG" 2>/dev/null; }

# result ok from to why
result() {
    say "result: ok=$1 $2 -> $3 $4"
    printf '{"ok":%s,"from":"%s","to":"%s","why":"%s","time":%s}\n' "$1" "$2" "$3" "$4" "$(date +%s)" >"$RESULT.new" &&
        mv "$RESULT.new" "$RESULT"
    sync
}

save() {
    rm -rf "$KEEP.new"
    mkdir -p "$KEEP.new" && chmod 700 "$KEEP.new" || return 1
    (
        cd "${R:-/}" || exit 1
        set --
        for f in usr/local/sbin/aisense usr/local/lib/aisense etc/aisense etc/sysusers.d/aisense.conf \
            etc/needrestart/conf.d/aisense.conf etc/sysctl.d/90-aisense.conf etc/systemd/system/aisense*.service var/lib/aisense; do
            [ -e "$f" ] && set -- "$@" "$f"
        done
        # What can be downloaded again is left out.
        tar -cf "$KEEP.new/files.tar" --exclude=var/lib/aisense/previous --exclude=var/lib/aisense/previous.new \
            --exclude=var/lib/aisense/log --exclude=var/lib/aisense/lists --exclude=var/lib/aisense/geoip --exclude=var/lib/aisense/rescue \
            --exclude=var/lib/aisense/update --exclude=var/lib/aisense/update.log --exclude=var/lib/aisense/update-result.json "$@"
    ) || return 1
    cp -p "$BIN" "$KEEP.new/aisense" || return 1
    "$BIN" version >"$KEEP.new/version" || return 1
    sync
    rm -rf "$KEEP"
    mv "$KEEP.new" "$KEEP" && sync
}

restore() {
    tar -xpf "$KEEP/files.tar" -C "${R:-/}" && sync
}

active() { systemctl is-active --quiet "$1"; }

# Whether the PPPoE services of two programs differ. Starting them again cuts the
# line, so it is done only then; a program that cannot tell counts as different.
differs() {
    a=$("$1" version --pppoe 2>/dev/null)
    b=$("$2" version --pppoe 2>/dev/null)
    case $a in pppoe:*) [ "$a" != "$b" ] ;; *) return 0 ;; esac
}
restart_others() { for u in $OTHERS; do systemctl try-restart "$u"; done; }

# Keeps in the log what the parts themselves said, before they are replaced.
evidence() {
    say "---- state of the parts when it failed"
    for u in aisense aisense-web $OTHERS; do
        echo "$u: $(systemctl is-active "$u" 2>&1), started again $(systemctl show -p NRestarts --value "$u" 2>&1) times" >>"$LOG"
    done
    say "---- what they wrote since the update began"
    journalctl --no-pager -q -o short-iso --since "@$BEGAN" -n 150 -u aisense -u aisense-web -u aisense-firewall -u aisense-pppoe -u aisense-pppoed 2>&1 | cut -c1-400 >>"$LOG"
    say "---- end of what they wrote"
}

# back why: puts the kept version back and starts it.
back() {
    say "failed: $1"
    [ -z "${BEGAN:-}" ] || evidence
    say "going back"
    old=$(cat "$KEEP/version" 2>/dev/null)
    new=$(cat "$KEEP/pending" 2>/dev/null)
    changed=
    if differs "$KEEP/aisense" "$BIN"; then changed=1; fi
    systemctl stop aisense aisense-web
    if restore; then
        why=$1
    else
        why="going back failed, see update.log"
        say "$why"
    fi
    systemctl daemon-reload
    systemctl restart aisense aisense-web
    [ -z "$changed" ] || restart_others
    rm -f "$KEEP/pending"
    result false "$old" "$new" "$why"
}

restarts() { for u in aisense aisense-web $OTHERS; do systemctl show -p NRestarts --value "$u"; done | tr '\n' ' '; }

# trouble new: what is wrong with the version just installed, nothing when well.
trouble() {
    active aisense || { echo "the service does not run"; return; }
    active aisense-web || { echo "the web page does not run"; return; }
    [ "$("$BIN" version 2>/dev/null)" = "$1" ] || { echo "the program does not start"; return; }
    "$BIN" health >/dev/null 2>&1 || { echo "the web page does not answer"; return; }
    nft list table inet aisense >/dev/null 2>&1 || { echo "the firewall rules are missing"; return; }
    for u in $WERE; do active "$u" || { echo "a connection service does not run"; return; }; done
    [ -z "$ROUTE" ] || [ -n "$(ip route show default)" ] || echo "the way to the Internet is gone"
}

# check new: true when the version stays well for long enough.
check() {
    end=$(($(date +%s) + WAIT))
    since=
    last=
    while :; do
        why=$(trouble "$1")
        count=$(restarts)
        now=$(date +%s)
        if [ -z "$why" ] && [ "$count" = "$last" ]; then
            since=${since:-$now}
            [ $((now - since)) -ge "$STEADY" ] && return 0
        else
            since=
            [ -n "$why" ] || why="a service keeps starting again"
        fi
        last=$count
        [ "$now" -ge "$end" ] && return 1
        sleep "$STEP"
    done
}

apply() {
    dir=$1
    shift
    # As in install.sh: the program of this processor takes the name aisense.
    if [ "$(uname -m)" = aarch64 ] && [ -f "$dir/aisense.arm64" ]; then mv -f "$dir/aisense.arm64" "$dir/aisense"; fi
    mkdir -p "$STATE" "$R/run"
    mkdir "$RUNNING" 2>/dev/null || { echo "an update is already running"; return 1; }
    trap 'rmdir "$RUNNING" 2>/dev/null' EXIT
    trap '' HUP INT # a lost SSH session must not leave half an update
    : >"$LOG"
    BEGAN=$(date +%s)
    [ -z "${AISENSE_FROM:-}" ] || say "downloaded from $AISENSE_FROM"
    say "step 1: checking the package"
    old=$("$BIN" version 2>/dev/null)
    new=$("$dir/aisense" version 2>/dev/null)
    if [ -z "$new" ]; then
        result false "$old" "" "the new program does not start"
        return 1
    fi
    WERE=
    for u in $OTHERS; do active "$u" && WERE="$WERE $u"; done
    ROUTE=$(ip route show default)
    say "step 2: keeping version $old"
    if ! save; then
        say "the installed version could not be kept, nothing was changed"
        result false "$old" "$new" "the installed version could not be kept, nothing was changed"
        return 1
    fi
    echo "$new" >"$KEEP/pending"
    sync
    say "step 3: installing $new over $old"
    if [ -t 1 ]; then
        (cd "$dir" && AISENSE_ON_TRIAL=1 ./install.sh "$@")
    else
        (cd "$dir" && AISENSE_ON_TRIAL=1 ./install.sh "$@") >>"$LOG" 2>&1
    fi || { back "the installation failed"; return 1; }
    if [ -n "${AISENSE_PPPOE_RESTART:-}" ] || differs "$KEEP/aisense" "$BIN"; then
        restart_others
    else
        say "PPPoE is unchanged and keeps running"
    fi
    say "step 4: trying $new for at least $STEADY seconds"
    if check "$new"; then
        rm -f "$KEEP/pending"
        # What was downloaded for this update has done its work; a package
        # unpacked by hand elsewhere is left alone.
        case $dir in "$STATE/update"/*) rm -rf "$STATE/update" ;; esac
        result true "$old" "$new" ""
        say "$new works"
        return 0
    fi
    back "$why"
    return 1
}

recover() {
    [ -e "$KEEP/pending" ] && [ ! -d "$RUNNING" ] || return 0
    say "an update did not finish before the machine stopped, going back"
    old=$(cat "$KEEP/version" 2>/dev/null)
    new=$(cat "$KEEP/pending")
    restore || { result false "$old" "$new" "going back failed, see update.log"; return 1; }
    systemctl --no-block daemon-reload
    rm -f "$KEEP/pending"
    result false "$old" "$new" "the machine restarted before the new version was proven"
}

main() {
    case "${1:-}" in
    apply) [ -n "${2:-}" ] || { echo "usage: update.sh apply DIR" >&2; return 2; }; shift; apply "$@" ;;
    recover) recover ;;
    rollback) [ -f "$KEEP/files.tar" ] || { echo "no version was kept" >&2; return 1; }; back "asked for by hand" ;;
    save) save ;;
    *) echo "usage: update.sh apply DIR | recover | rollback | save" >&2; return 2 ;;
    esac
}

# Everything is read before anything runs: the installation replaces this file.
main "$@"; exit
