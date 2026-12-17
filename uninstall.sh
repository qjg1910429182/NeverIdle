#!/usr/bin/env bash
set -euo pipefail
[[ $EUID == 0 ]] || { printf '%s\n' 'Run as root'; exit 1; }
[[ -f /etc/systemd/system/neveridle.service ]] || { printf '%s\n' 'No managed installation found'; exit 1; }
grep -q 'NeverIdle resource workload (hardened, no network)' /etc/systemd/system/neveridle.service || { printf '%s\n' 'Unrecognized service; refusing removal'; exit 1; }
read -r -p 'Type REMOVE to stop and remove NeverIdle: ' answer
[[ $answer == REMOVE ]] || exit 1
systemctl disable --now neveridle.service
rm -f /etc/systemd/system/neveridle.service
rm -f /opt/neveridle/neveridle
rmdir /opt/neveridle
systemctl daemon-reload
if id neveridle >/dev/null 2>&1; then userdel neveridle; fi
printf '%s\n' 'Removed. Other services and network settings are unchanged.'
