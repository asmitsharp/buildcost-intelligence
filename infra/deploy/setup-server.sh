#!/usr/bin/env bash
# One-time setup for the BuildCost server (Ubuntu 22.04 or 24.04, x86 or Arm).
# On AWS Lightsail the CloudFormation stack in infra/aws installs this script as
# /usr/local/sbin/buildcost-setup and runs the non-interactive part at first boot. Open the
# instance's browser terminal (Lightsail console > buildcost-server > Connect using SSH) and run:
#   sudo buildcost-setup
# On any other Ubuntu server, copy this file over and run: sudo bash setup-server.sh
# It asks for three things, typed into the terminal and never echoed:
#   - the Infisical project id and the machine identity's client id and client secret
#   - a GitHub runner registration token (repo Settings > Actions > Runners > New self-hosted runner)
# It installs Docker, the Infisical CLI and a GitHub Actions runner that runs deploys as user "deploy".
# It opens only SSH, HTTP and HTTPS in the firewall. Caddy gets the HTTPS certificates itself.
# PREPARE_ONLY=1 stops before the questions (used at first boot on Lightsail).
set -euo pipefail

if [[ $EUID -ne 0 ]]; then echo "run with sudo" >&2; exit 1; fi
REPO_URL="${REPO_URL:-https://github.com/asmitsharp/buildcost-intelligence}"

echo "==> Packages and Docker"
apt-get -o DPkg::Lock::Timeout=600 update
apt-get -o DPkg::Lock::Timeout=600 install -y ca-certificates curl gnupg jq unattended-upgrades ufw
install -m 0755 -d /etc/apt/keyrings
. /etc/os-release
curl -fsSL "https://download.docker.com/linux/ubuntu/gpg" -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu ${VERSION_CODENAME} stable" \
  > /etc/apt/sources.list.d/docker.list
apt-get -o DPkg::Lock::Timeout=600 update
apt-get -o DPkg::Lock::Timeout=600 install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
systemctl enable --now docker
# Keep Docker logs from filling the disk.
cat > /etc/docker/daemon.json <<'JSON'
{ "log-driver": "local", "log-opts": { "max-size": "20m", "max-file": "3" } }
JSON
systemctl restart docker

echo "==> Firewall: SSH, HTTP and HTTPS only"
ufw allow OpenSSH
ufw allow 80/tcp
ufw allow 443/tcp
ufw allow 443/udp
ufw --force enable

echo "==> Swap (helps the PDF worker and image builds on a small server)"
if ! swapon --show | grep -q .; then
  fallocate -l 4G /swapfile
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
  echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

echo "==> Infisical CLI"
curl -1sLf 'https://artifacts-cli.infisical.com/setup.deb.sh' | bash
apt-get -o DPkg::Lock::Timeout=600 update && apt-get -o DPkg::Lock::Timeout=600 install -y infisical

echo "==> Deploy user"
id deploy >/dev/null 2>&1 || useradd --create-home --shell /bin/bash deploy
usermod -aG docker deploy
echo 'd /run/buildcost 0700 deploy deploy -' > /etc/tmpfiles.d/buildcost.conf
systemd-tmpfiles --create /etc/tmpfiles.d/buildcost.conf

echo "==> Settings folder"
install -d -m 0750 -o root -g deploy /etc/buildcost
install -d -m 0755 -o deploy -g deploy /etc/buildcost/sites
if [[ -f /etc/buildcost/aws.env ]]; then
  chown root:deploy /etc/buildcost/aws.env
  chmod 0640 /etc/buildcost/aws.env
fi
if [[ "${PREPARE_ONLY:-0}" == 1 ]]; then
  echo "==> Prepared. Run 'sudo buildcost-setup' to connect Infisical and GitHub."
  exit 0
fi
echo "==> Infisical machine identity (input is hidden)"
if [[ ! -s /etc/buildcost/infisical.env ]]; then
  read -rp  "Infisical project id: " project_id
  read -rsp "Machine identity client id: " client_id; echo
  read -rsp "Machine identity client secret: " client_secret; echo
  umask 027
  cat > /etc/buildcost/infisical.env <<ENVFILE
INFISICAL_PROJECT_ID=${project_id}
INFISICAL_UNIVERSAL_AUTH_CLIENT_ID=${client_id}
INFISICAL_UNIVERSAL_AUTH_CLIENT_SECRET=${client_secret}
ENVFILE
  chown root:deploy /etc/buildcost/infisical.env
  chmod 0640 /etc/buildcost/infisical.env
else
  echo "/etc/buildcost/infisical.env already exists, keeping it"
fi

echo "==> GitHub Actions runner"
RUNNER_DIR=/home/deploy/actions-runner
if [[ ! -f "$RUNNER_DIR/.runner" ]]; then
  case "$(uname -m)" in
    aarch64|arm64) arch=arm64 ;;
    x86_64) arch=x64 ;;
    *) echo "unsupported CPU $(uname -m)" >&2; exit 1 ;;
  esac
  version=$(curl -fsSL https://api.github.com/repos/actions/runner/releases/latest | jq -r .tag_name | sed 's/^v//')
  sudo -u deploy mkdir -p "$RUNNER_DIR"
  curl -fsSL "https://github.com/actions/runner/releases/download/v${version}/actions-runner-linux-${arch}-${version}.tar.gz" \
    | sudo -u deploy tar -xz -C "$RUNNER_DIR"
  "$RUNNER_DIR/bin/installdependencies.sh"
  read -rsp "GitHub runner registration token: " runner_token; echo
  sudo -u deploy "$RUNNER_DIR/config.sh" --unattended --url "$REPO_URL" --token "$runner_token" \
    --name "$(hostname)" --labels buildcost --work _work --replace
  (cd "$RUNNER_DIR" && ./svc.sh install deploy && ./svc.sh start)
else
  echo "runner already registered, keeping it"
fi

echo "==> Done. Tell Claude the server is ready so deploys can be switched on."
