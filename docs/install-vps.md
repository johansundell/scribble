# Installing the server on a VPS for the first time

This guide installs `scribble-server` on a fresh Linux VPS, behind nginx with HTTPS. Then you can turn on automatic deploys with [`deploy-vps.md`](deploy-vps.md), which starts from what this guide sets up.

The result:

- `scribble-server` in `/opt/scribble`, running as the systemd service `scribble-server`, with its settings in `/opt/scribble/.env` and its notes in `/opt/scribble/scribble-server.db`.
- The server listening on `127.0.0.1:8082` only, so plain HTTP never leaves the machine.
- nginx in front, serving HTTPS at your domain (`notes.example.com` below).
- The web app at `https://notes.example.com/`, with login codes from an authenticator app. The CLI and the desktop app log in with the same codes.

You need a VPS running Debian or Ubuntu, a domain name with a DNS `A` record that points to it, and `sudo`.

Do the steps in order. Each one ends with a check.

## 1. Install the binary

Pick the latest release on the [releases page](https://github.com/johansundell/scribble/releases), for example `v0.0.9`. On the VPS:

```bash
TAG=v0.0.9
ARCH=amd64   # arm64 on an ARM VPS (uname -m prints aarch64)
NAME=scribble_${TAG}_linux_${ARCH}

cd /tmp
curl -fsSLO https://github.com/johansundell/scribble/releases/download/$TAG/$NAME.tar.gz
curl -fsSLO https://github.com/johansundell/scribble/releases/download/$TAG/$NAME.sha512
sha512sum -c $NAME.sha512
tar -xzf $NAME.tar.gz scribble-server

sudo install -d -o root -g root -m 0755 /opt/scribble
sudo install -o root -g root -m 0755 scribble-server /opt/scribble/scribble-server
rm scribble-server $NAME.tar.gz $NAME.sha512
```

**Check:** `sha512sum -c` printed `OK`, and `ls -l /opt/scribble` shows `scribble-server`.

## 2. Write the settings

The server reads `.env` from the folder its binary is in. Create the secrets first:

```bash
openssl rand -base64 33   # SETUP_TOKEN: opens the authenticator setup page
openssl rand -base64 33   # SESSION_SECRET: signs the web app's login cookie
head -c 20 /dev/urandom | base32   # WEB_TOTP_SECRET: makes the login codes
```

Then create `/opt/scribble/.env` and paste the values in:

```bash
sudo install -o root -g root -m 0600 /dev/null /opt/scribble/.env
sudo nano /opt/scribble/.env
```

```sh
PORT=127.0.0.1:8082
SETUP_TOKEN=<the first value>

# nginx runs on this host: believe its X-Forwarded-For, and nobody else's.
TRUSTED_PROXIES=127.0.0.1

# Login codes for the web app, the CLI and the desktop app. Required.
WEB_TOTP_SECRET=<the third value>
SESSION_SECRET=<the second value>
```

- `.env` holds the token and the secrets, so only root may read it (`0600`).
- `SETUP_TOKEN` only opens the web app's **Set up authenticator** page (`/totp-setup`). It is not an API login. Without it, the server makes up a new token at every start and writes it to the log. Older guides call it `AUTH_TOKEN`; that name still works, with a warning in the log.
- The server does not start without `WEB_TOTP_SECRET` and `SESSION_SECRET` (#223).
- `TRUSTED_PROXIES=127.0.0.1` is needed behind nginx: without it, every visitor gets nginx's address, and the web app's limit of 5 wrong codes per address applies to everyone at once.
- `WEB_TOTP_SECRET` must be base32 of at least 16 bytes (the command above makes 20). `SESSION_SECRET` must be at least 32 characters and not the same as `SETUP_TOKEN`. If either is wrong, the server won't start, and says why in the log.

All settings are listed in [`service-template.md`](service-template.md#configuration). The web app is described in the [README](../README.md#web-app).

**Check:** `sudo cat /opt/scribble/.env` shows your values, and `ls -l /opt/scribble/.env` shows `-rw-------`.

## 3. Install and start the service

```bash
cd /opt/scribble
sudo ./scribble-server -service install
sudo ./scribble-server -service start
```

This creates the systemd service `scribble-server`, which starts on boot.

**Check:**

```bash
systemctl status scribble-server --no-pager
curl -s -H 'Accept: application/json' http://127.0.0.1:8082/healthz
```

The service is `active (running)`, and `curl` prints JSON with `"dbStatus":"OK"`. `journalctl -u scribble-server -n 20` shows `web app is on at /`. If the service doesn't start, that log tells you why, for example a wrong `WEB_TOTP_SECRET`.

## 4. Put nginx in front

Install nginx and certbot, and get a certificate:

```bash
sudo apt install nginx certbot
sudo install -d /var/www/certbot
```

Copy [`docs/nginx/notes.sudde.net.conf`](nginx/notes.sudde.net.conf) to `/etc/nginx/sites-available/scribble`, and replace `notes.sudde.net` with your domain everywhere in it. The file expects the certificate to exist already, so comment out the whole `listen 443` server block for now. Then:

```bash
sudo ln -s /etc/nginx/sites-available/scribble /etc/nginx/sites-enabled/scribble
sudo nginx -t && sudo systemctl reload nginx
sudo certbot certonly --webroot -w /var/www/certbot -d notes.example.com
```

Now uncomment the `listen 443` block again and reload:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

The config passes `Host` and `X-Forwarded-For` to scribble. The web app needs both: `Host` for its check that a form came from your own site, and `X-Forwarded-For` (with `TRUSTED_PROXIES`) for the visitor's address.

**Check:** from your own machine:

```bash
curl -s -H 'Accept: application/json' https://notes.example.com/healthz
curl -s -o /dev/null -w '%{http_code}\n' https://notes.example.com/notes
```

The first prints the same JSON as in step 3. The second prints `401`: the notes need a login.

## 5. Try the clients

- **Web app:** open `https://notes.example.com/` in a browser or on your phone. Choose **Set up authenticator**, enter `SETUP_TOKEN`, and scan the QR code with Google Authenticator or another authenticator app. Test a code on that page, then log in with a code from the app.
- **CLI:** run `sn login https://notes.example.com` and enter a code from the app (see the [README](../README.md#quick-start)).
- **Desktop app:** open **File > Settings…**, enter `https://notes.example.com` and a code from the app.

**Check:** `sn new "Hello" "first note"` works, and the web app shows the page with "Log out" after the code.

## Next

- Turn on automatic deploys of new releases: [`deploy-vps.md`](deploy-vps.md).
- Schedule daily backups of the notes: [`deploy-vps.md`, step 9](deploy-vps.md#9-schedule-daily-backups), and copy them off the server (see [Backups](../README.md#backups) in the README).
- Install another instance on the same VPS, for example for another person: [`install-instance.md`](install-instance.md).
- Show a line of [news](install-instance.md#news) under the logo, shared with the other instances: add `NEWS_FILE=/var/lib/scribble/news` and `NEWS_NAME=<your name>` to `/opt/scribble/.env`, and restart the service.
- To change a setting, edit `/opt/scribble/.env` and run `sudo systemctl restart scribble-server`. Changing any setting this way also clears a web login lockout. A new `WEB_TOTP_SECRET` means adding the server to the authenticator app again. Changing `SESSION_SECRET` logs every browser out.
