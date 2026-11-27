#!/usr/bin/env bash
# One-time setup of a fresh Ubuntu 24.04 server, run as root:
#   ssh ubuntu@SERVER 'sudo bash -s' < deploy/setup-server.sh
# Updates the system, turns on automatic security updates, opens only SSH and
# HTTP(S), turns off SSH password login and installs Docker from its official
# apt repository (https://docs.docker.com/engine/install/ubuntu/).
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive

apt-get update
apt-get -y full-upgrade
apt-get -y install ca-certificates curl git ufw unattended-upgrades

ufw allow OpenSSH
ufw allow 80/tcp
ufw allow 443
ufw --force enable

# key login only; the image already had a key installed for this user
echo 'PasswordAuthentication no' > /etc/ssh/sshd_config.d/10-no-password.conf
systemctl try-reload-or-restart ssh  # 24.04 starts sshd per connection; new logins read the file anyway

install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
	> /etc/apt/sources.list.d/docker.list
apt-get update
apt-get -y install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

docker compose version
ufw status
