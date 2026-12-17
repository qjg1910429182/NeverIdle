#!/usr/bin/env bash
# Install only when explicitly invoked on a target host as root.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
if [[ "${1:-}" == --check ]]; then
  sha256sum -c SHA256SUMS
  bash -n install.sh uninstall.sh
  printf '%s\n' 'Package integrity and shell syntax: OK (no host changes)'
  exit 0
fi
[[ ${1:-} == --install ]] || { printf '%s\n' 'Usage: bash install.sh --check | --install'; exit 2; }
[[ $EUID == 0 ]] || { printf '%s\n' 'Run with sudo bash install.sh --install'; exit 1; }
[[ -d /run/systemd/system && -f /sys/fs/cgroup/cgroup.controllers ]] || { printf '%s\n' 'Requires systemd and unified cgroup v2'; exit 1; }
[[ $(uname -m) == aarch64 ]] || { printf '%s\n' 'This installer is for Linux ARM64 only'; exit 1; }
[[ ! -e /opt/neveridle && ! -e /etc/systemd/system/neveridle.service ]] || { printf '%s\n' 'Existing installation detected. Stop here; review before replacing.'; exit 1; }
! getent passwd neveridle >/dev/null || { printf '%s\n' 'User neveridle already exists; refusing to reuse it'; exit 1; }
! getent group neveridle >/dev/null || { printf '%s\n' 'Group neveridle already exists; refusing to reuse it'; exit 1; }
awk '/MemTotal:/{exit !($2 >= 8*1024*1024)}' /proc/meminfo || { printf '%s\n' 'Requires at least 8 GiB host RAM'; exit 1; }
awk '/MemAvailable:/{exit !($2 >= 5*1024*1024)}' /proc/meminfo || { printf '%s\n' 'Requires at least 5 GiB available RAM before allocating fixed 3 GiB'; exit 1; }
[[ $(getconf _NPROCESSORS_ONLN) == 2 ]] || { printf '%s\n' 'Default CPU quota is designed for 2-vCPU hosts; review before installing elsewhere'; exit 1; }
sha256sum -c SHA256SUMS
systemd-analyze verify neveridle.service
printf '%s\n' 'Fixed 3 GiB RAM; adaptive CPU target 15%; aggregate CPU cap 40% of one core.' 'No guarantee against Oracle reclamation. Runtime has no network access.'
read -r -p 'Type INSTALL to enable and start this service: ' answer
[[ $answer == INSTALL ]] || { printf '%s\n' 'Cancelled; no host changes'; exit 1; }
created_user=0
rollback() {
  rc=$?
  if (( rc != 0 )); then
    systemctl disable --now neveridle.service >/dev/null 2>&1 || true
    rm -f /etc/systemd/system/neveridle.service
    rm -rf /opt/neveridle
    systemctl daemon-reload || true
    if (( created_user )); then userdel neveridle || true; fi
    printf '%s\n' 'Installation failed; new service and files rolled back.' >&2
  fi
  exit "$rc"
}
trap rollback EXIT
useradd --system --user-group --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin neveridle
created_user=1
install -d -m 0755 /opt/neveridle
install -m 0755 dist/neveridle-linux-arm64 /opt/neveridle/neveridle
install -m 0644 neveridle.service /etc/systemd/system/neveridle.service
systemctl daemon-reload
systemctl enable --now neveridle.service
sleep 15
systemctl is-active --quiet neveridle.service
systemctl show neveridle.service -p ActiveState -p SubState -p User -p CPUWeight -p CPUQuotaPerSecUSec -p MemoryCurrent -p MemoryMax -p PrivateNetwork -p NoNewPrivileges
journalctl -u neveridle.service -n 12 --no-pager
printf '%s\n' 'Installed. Does not change SSH, sysctl, firewall, Xray or existing services.'
