#!/usr/bin/env bash
# Installs another scribble instance on a VPS that already runs the main
# server, for example for another person. See docs/install-instance.md.
#
# The instance <name> lives in /opt/scribble-<name> and runs as the systemd
# service scribble-<name>, on a free port on 127.0.0.1. nginx serves it over
# HTTPS at <domain>. deploy.sh finds it by its folder, so it gets each release.
#
# Everything is checked before anything is changed. If a step fails after
# that, what this run added is removed again, so the same command can be run
# once more. Only a certificate, certbot's web folder and nginx's logs stay.
#
# Usage: sudo install-instance.sh <name> <domain>
set -euo pipefail
export LC_ALL=C

# The tests change these in the environment.
ROOT="${ROOT:-/opt}"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"
CRON_DIR="${CRON_DIR:-/etc/cron.d}"
NGINX_DIR="${NGINX_DIR:-/etc/nginx}"
LETSENCRYPT_DIR="${LETSENCRYPT_DIR:-/etc/letsencrypt}"
WEBROOT="${WEBROOT:-/var/www/certbot}"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-30}"
BIN=scribble-server
MAIN="$ROOT/scribble/$BIN"

# --- Checks. Nothing is changed until they have all passed.

refuse() {
	echo "$*" >&2
	echo "nothing was changed" >&2
	exit 2
}

if (($# != 2)); then
	refuse "usage: install-instance.sh <name> <domain>, for example: install-instance.sh isabel isabel.example.com"
fi
NAME=$1
DOMAIN=$2

if [[ ! "$NAME" =~ ^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$ ]]; then
	refuse "invalid name '$NAME': use up to 32 of a-z, 0-9 and -, with no - first or last"
fi
if [[ "$NAME" == server ]]; then
	refuse "the name 'server' is taken: scribble-server is the main server's service"
fi
label='[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?'
if ((${#DOMAIN} > 253)) || [[ ! "$DOMAIN" =~ ^($label\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])$ ]]; then
	refuse "invalid domain '$DOMAIN': use a full name in lowercase, such as isabel.example.com"
fi

if [[ "$(id -u)" != 0 ]]; then
	refuse "run it as root, with sudo"
fi
for c in base32 certbot curl flock logger nginx openssl ss systemctl; do
	command -v "$c" >/dev/null || refuse "$c is not installed"
done
if [[ ! -x "$MAIN" ]]; then
	refuse "no main server at $MAIN; install it first (docs/install-vps.md)"
fi
for d in "$SYSTEMD_DIR" "$CRON_DIR" "$NGINX_DIR/sites-available" "$NGINX_DIR/sites-enabled"; do
	[[ -d "$d" ]] || refuse "there is no folder $d"
done

# Two runs at once could pick the same port. The lock is on the main server's
# folder, so it needs no file of its own, and it ends with the script.
exec 9<"$ROOT/scribble"
flock -n 9 || refuse "another install-instance.sh is running"

SERVICE="scribble-$NAME"
DIR="$ROOT/$SERVICE"
UNIT="$SYSTEMD_DIR/$SERVICE.service"
CRON="$CRON_DIR/$SERVICE"
SITE="$NGINX_DIR/sites-available/$SERVICE"
SITE_LINK="$NGINX_DIR/sites-enabled/$SERVICE"
# Names have no _, so two instances never get the same upstream.
UPSTREAM="scribble_${NAME//-/_}"

for f in "$DIR" "$UNIT" "$CRON" "$SITE" "$SITE_LINK"; do
	if [[ -e "$f" || -L "$f" ]]; then
		refuse "the name '$NAME' is in use: $f already exists"
	fi
done

if ! config=$(nginx -T 2>&1); then
	refuse "nginx does not accept its current settings, so fix them first:"$'\n'"$config"
fi
# One directive per line, without comments, then one name per line.
names=$(sed 's/#.*//' <<<"$config" | tr '\n' ' ' | tr ';{}' '\n' |
	awk '$1 == "server_name" { for (i = 2; i <= NF; i++) print tolower($i) }' | tr -d "\"'")
if grep -Fxq -- "$DOMAIN" <<<"$names"; then
	refuse "nginx already serves $DOMAIN"
fi
# certbot keeps a certificate that exists, and its renewal settings. One from
# an earlier run of this script reloads nginx; another one may not.
renewal="$LETSENCRYPT_DIR/renewal/$DOMAIN.conf"
if [[ -e "$renewal" ]] && ! grep -q '^renew_hook *=.*reload nginx' "$renewal"; then
	refuse "$DOMAIN already has a certificate, which does not reload nginx when it is renewed. If nothing uses it, remove it with: certbot delete --cert-name $DOMAIN"
fi

# port_of dir prints the port from PORT in dir/.env, as in deploy.sh.
port_of() {
	sed -nE "s/^[[:space:]]*(export[[:space:]]+)?PORT[[:space:]]*=[[:space:]]*[\"']?[^\"'#[:space:]]*:([0-9]+).*/\2/p" "$1/.env" | tail -n 1
}

# A port is taken if a program listens on it, on any address, or if an
# instance has it in its .env, because that instance may be stopped.
sockets=$(ss -H -ltn) || refuse "ss could not list the ports in use"
taken=$(awk '{ sub(/.*:/, "", $4); print $4 }' <<<"$sockets")
for env in "$ROOT"/scribble/.env "$ROOT"/scribble-*/.env; do
	if [[ -e "$env" ]]; then
		taken+=$'\n'$(port_of "${env%/.env}")
	fi
done
PORT=8082
while grep -Fxq "$PORT" <<<"$taken"; do
	PORT=$((PORT + 1))
	((PORT < 9000)) || refuse "no free port from 8082 to 8999"
done

# --- Changes.

# step what [hint] says what comes next. If it fails, undo prints both.
step() {
	STEP=$1
	HINT=${2:-}
	echo "--- $STEP"
}

# undo runs when the script ends, also when it is interrupted or the SSH
# connection is lost. Unless the install is done, it removes what this run
# added. The checks made sure that none of it was there before.
undo() {
	local left=()
	((DONE == 0)) || return 0
	trap '' INT TERM HUP PIPE
	set +e
	{
		echo
		echo "FAILED: $STEP"
		[[ -z "$HINT" ]] || echo "$HINT"
		if [[ -e "$UNIT" ]]; then
			echo "The last lines in the log of $SERVICE:"
			journalctl -u "$SERVICE" -n 20 --no-pager
			systemctl disable --now "$SERVICE" || left+=("the service $SERVICE may still run")
			rm -f "$UNIT" || left+=("$UNIT")
			systemctl daemon-reload
		fi
		rm -f "$CRON" || left+=("$CRON")
		if [[ -L "$SITE_LINK" ]]; then
			rm -f "$SITE_LINK" || left+=("$SITE_LINK")
			reload_nginx || left+=("nginx may still serve $DOMAIN: run nginx -t && systemctl reload nginx")
		fi
		rm -f "$SITE" || left+=("$SITE")
		rm -rf "$DIR" || left+=("$DIR")
		echo
		if ((${#left[@]})); then
			echo "Not everything that was added could be removed. Clean this up by hand:"
			printf -- '- %s\n' "${left[@]}"
			echo "Then fix the problem above and run the same command again."
		else
			echo "What was added is removed again. Fix the problem above and run the same command again."
		fi
		if [[ -e "$LETSENCRYPT_DIR/live/$DOMAIN" ]]; then
			echo "The certificate for $DOMAIN is kept for that. If you give up instead, remove it with: certbot delete --cert-name $DOMAIN"
		fi
	} >&2
	exit 1
}

# put mode file writes stdin to a new file, which nobody else can read before
# it has its mode.
put() {
	(umask 077 && cat >"$2")
	chmod "$1" "$2"
}

# wait_for url waits until the server answers there.
wait_for() {
	local deadline=$((SECONDS + HEALTH_TIMEOUT)) err
	while ((SECONDS < deadline)); do
		if err=$(curl -fsS --max-time 5 -H 'Accept: application/json' "$1" 2>&1 >/dev/null); then
			return 0
		fi
		sleep 1
	done
	echo "${err:-no answer}" >&2
	return 1
}

# reload_nginx checks every site first, so a mistake never stops the others.
reload_nginx() {
	nginx -t && systemctl reload nginx
}

echo "installing $SERVICE for https://$DOMAIN on 127.0.0.1:$PORT"

# If this fails, the folder is not ours to remove, so undo is set after it.
# Only root may look in it, because it holds the notes.
mkdir -m 0700 "$DIR"
STEP="" HINT="" DONE=0
trap undo EXIT

step "write the settings to $DIR/.env"
SETUP_TOKEN=$(openssl rand -hex 16)
SESSION_SECRET=$(openssl rand -hex 32)
WEB_TOTP_SECRET=$(head -c 20 /dev/urandom | base32)
put 0600 "$DIR/.env" <<EOF
PORT=127.0.0.1:$PORT
# Opens https://$DOMAIN/totp-setup, and nothing else.
SETUP_TOKEN=$SETUP_TOKEN
# nginx runs on this host: believe its X-Forwarded-For, and nobody else's.
TRUSTED_PROXIES=127.0.0.1
WEB_TOTP_SECRET=$WEB_TOTP_SECRET
SESSION_SECRET=$SESSION_SECRET
# The news row, shared by the instances. NEWS_NAME=<name> says who posts here.
NEWS_FILE=/var/lib/scribble/news
EOF

# A copy, because the server reads the .env beside its binary.
step "copy the main server's binary"
install -m 0755 "$MAIN" "$DIR/$BIN"

step "start the service $SERVICE"
put 0644 "$UNIT" <<EOF
[Unit]
Description=scribble $NAME ($DOMAIN)
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=$DIR/$BIN
WorkingDirectory=$DIR
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now "$SERVICE"

step "wait for http://127.0.0.1:$PORT/healthz"
wait_for "http://127.0.0.1:$PORT/healthz"

step "schedule the daily backup in $CRON"
put 0644 "$CRON" <<EOF
# Daily backup of $SERVICE to $DIR/backups.
0 3 * * * root cd $DIR && $DIR/$BIN backup 2>&1 | logger -t $SERVICE-backup
EOF

# certbot needs the site to get the certificate, and the HTTPS part of the
# site needs the certificate. So the HTTP part goes first.
http_site() {
	cat <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name $DOMAIN;

    location /.well-known/acme-challenge/ {
        root $WEBROOT;
    }

    location / {
        return 301 https://\$host\$request_uri;
    }
}
EOF
}

# The same site as docs/nginx/demo1.sudde.net.conf; a test compares them.
full_site() {
	cat <<EOF
# $SERVICE, written by install-instance.sh.

upstream $UPSTREAM {
    server 127.0.0.1:$PORT;
    keepalive 16;
}

EOF
	http_site
	cat <<EOF

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name $DOMAIN;

    ssl_certificate     $LETSENCRYPT_DIR/live/$DOMAIN/fullchain.pem;
    ssl_certificate_key $LETSENCRYPT_DIR/live/$DOMAIN/privkey.pem;
    ssl_protocols       TLSv1.2 TLSv1.3;

    add_header Strict-Transport-Security "max-age=31536000" always;

    # Note bodies may be up to 4 MB; nginx's default is 1 MB.
    client_max_body_size 5m;

    access_log /var/log/nginx/$DOMAIN.access.log;
    error_log  /var/log/nginx/$DOMAIN.error.log;

    location / {
        proxy_pass http://$UPSTREAM;
        proxy_http_version 1.1;
        proxy_set_header Connection "";

        # The web app checks that a form's Origin matches Host, and the
        # server believes X-Forwarded-For only with TRUSTED_PROXIES=127.0.0.1.
        proxy_set_header Host              \$host;
        proxy_set_header X-Real-IP         \$remote_addr;
        proxy_set_header X-Forwarded-For   \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;

        # A little above the server's own TIMEOUT (15 s by default).
        proxy_read_timeout 30s;
    }
}
EOF
}

step "add the HTTP site and reload nginx"
[[ -d "$WEBROOT" ]] || install -d -m 0755 "$WEBROOT"
http_site | put 0644 "$SITE"
ln -s "$SITE" "$SITE_LINK"
reload_nginx

step "get a certificate for $DOMAIN" \
	"Check that the DNS records of $DOMAIN point to this server, and that port 80 is open. certbot's own message is above."
certbot certonly --webroot -w "$WEBROOT" -d "$DOMAIN" --cert-name "$DOMAIN" \
	--non-interactive --keep-until-expiring --deploy-hook 'systemctl reload nginx'

step "add the HTTPS site and reload nginx"
full_site | put 0644 "$SITE"
reload_nginx

step "wait for https://$DOMAIN/healthz" \
	"The service answers on 127.0.0.1:$PORT, but not through nginx. Check that port 443 is open, and look in /var/log/nginx/$DOMAIN.error.log."
wait_for "https://$DOMAIN/healthz"
DONE=1

cat <<EOF

$SERVICE is installed.

Address:     https://$DOMAIN
Setup token: $SETUP_TOKEN

Its owner opens https://$DOMAIN/totp-setup, enters the setup token and adds
Scribble to an authenticator app. Send the token privately: whoever has it can
log in.
EOF
