# The public demo at demo1.sudde.net

This guide sets up the public demo (#161) as a second instance on the VPS that already runs `notes.sudde.net` ([`install-vps.md`](install-vps.md), [`deploy-vps.md`](deploy-vps.md)). Anyone can open the web app with an authenticator app set up from the QR code on its login screen, and log in to it from `sn` (`sn login`) or `scribble-gui` (**File > Settings…**) with a code from the same app. Every night a timer replaces its database and loads the sample notes from [`demo/notes`](../demo/notes) again.

The result:

- `scribble-server` and `sn` in `/opt/scribble-demo`, running as the systemd service `scribble-demo`, with its own `.env` and its notes in `/opt/scribble-demo/scribble-server.db`.
- The demo listening on `127.0.0.1:8083`. The real server stays on `127.0.0.1:8082`.
- nginx serving HTTPS at `demo1.sudde.net`.
- A timer that runs [`scripts/demo-reset.sh`](../scripts/demo-reset.sh) at 04:00 Europe/Stockholm.
- `deploy.sh` updating the demo on every release, like every other instance on the VPS.

The TOTP secret and the session secret are only in the demo's `.env`. Nothing about the demo is built into the binaries, so a real server that misses a setting never runs with them.

You need a DNS `A` record for `demo1.sudde.net` that points to the VPS, and `sudo`. Do the steps in order. Each one ends with a check.

## 1. Install the binaries

Copy the real server's binary, and get `sn` from the same release. The reset script loads the sample notes with it. On the VPS:

```bash
TAG=$(curl -s -H 'Accept: application/json' http://127.0.0.1:8082/healthz | grep -o '"version":"[^"]*"' | cut -d'"' -f4)
ARCH=amd64   # arm64 on an ARM VPS (uname -m prints aarch64)
NAME=scribble_${TAG}_linux_${ARCH}

cd /tmp
curl -fsSLO https://github.com/johansundell/scribble/releases/download/$TAG/$NAME.tar.gz
curl -fsSLO https://github.com/johansundell/scribble/releases/download/$TAG/$NAME.sha512
sha512sum -c $NAME.sha512
tar -xzf $NAME.tar.gz scribble-server sn

sudo install -d -o root -g root -m 0755 /opt/scribble-demo
sudo install -o root -g root -m 0755 scribble-server sn /opt/scribble-demo/
rm scribble-server sn $NAME.tar.gz $NAME.sha512
```

The reset script logs in with `sn login`, with a code it makes from the TOTP secret. It needs `oathtool` for that:

```bash
sudo apt install oathtool
```

**Check:** `sha512sum -c` printed `OK`, `ls -l /opt/scribble-demo` shows `scribble-server` and `sn`, and `oathtool --version` prints a version.

> Use a copy, not a link to `/opt/scribble/scribble-server`. The server reads the `.env` beside its binary, and a link would make the demo read the real server's `.env`.

## 2. Write the settings

Make a new session secret. Don't reuse the real server's, and don't use one that was ever published:

```bash
openssl rand -base64 33
```

Create `/opt/scribble-demo/.env`:

```bash
sudo install -o root -g root -m 0600 /dev/null /opt/scribble-demo/.env
sudo nano /opt/scribble-demo/.env
```

```sh
PORT=127.0.0.1:8083
WEB_TOTP_SECRET=<the output of: head -c 20 /dev/urandom | base32>
SESSION_SECRET=<the value from openssl>
WEB_LOGIN_HINT="Demo: scan the QR code with an authenticator app. Notes are reset every night."
PUBLIC_DEMO=true
TRUSTED_PROXIES=127.0.0.1
```

- There is no `SETUP_TOKEN`. `PUBLIC_DEMO=true` (#175) shows the TOTP secret on the login screen: a QR code, a link that opens the authenticator app on a phone, and the secret as text. So visitors don't need the **Set up authenticator** page, and the server's random setup token for each start is enough. Never set `PUBLIC_DEMO` on the real server.
- Visitors log in to the web app, `sn` and `scribble-gui` with codes from the same secret. The API takes no static token (#223).
- A code logs in only once (#172), and every visitor's app makes the same codes, so two visitors who log in within the same 30 seconds may need to wait for the next code.
- The session secret stays on the VPS. It is not in the repo, because anyone who knows it can make a login cookie.
- `TRUSTED_PROXIES=127.0.0.1` gives each visitor their own limit of 5 wrong codes in 15 minutes. With `PUBLIC_DEMO=true`, wrong codes never lock web login for everyone, so one visitor can't lock out the rest.
- The demo has no [news](install-instance.md#news), because anyone could post it to the other instances. The server ignores `NEWS_FILE` when `PUBLIC_DEMO=true`, and says so in the log.

**Check:** `ls -l /opt/scribble-demo/.env` shows `-rw-------`.

## 3. Install and start the service

`scribble-server -service install` always names its service `scribble-server`, which the real server already uses. So write the demo's unit by hand:

```bash
sudo tee /etc/systemd/system/scribble-demo.service >/dev/null <<'EOF'
[Unit]
Description=scribble demo (demo1.sudde.net)
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/opt/scribble-demo/scribble-server
WorkingDirectory=/opt/scribble-demo
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now scribble-demo
```

**Check:**

```bash
systemctl status scribble-demo --no-pager
curl -s -H 'Accept: application/json' http://127.0.0.1:8083/healthz
```

The service is `active (running)`, and `curl` prints JSON with `"dbStatus":"OK"`. `journalctl -u scribble-demo -n 20` shows `PUBLIC_DEMO is on`.

## 4. Put nginx in front

Follow [`demo-nginx.md`](demo-nginx.md). It adds the site `demo1.sudde.net` beside the real one, gets its certificate, and checks that each name reaches its own server. In short: [`docs/nginx/demo1.sudde.net.conf`](nginx/demo1.sudde.net.conf) is the real site's file with the demo's name, certificate, logs and port, and an upstream called `scribble_demo`, so the two sites don't clash.

**Check:** from your own machine:

```bash
curl -s -H 'Accept: application/json' https://demo1.sudde.net/healthz
curl -s -o /dev/null -w '%{http_code}\n' https://demo1.sudde.net/notes
```

The first prints the same JSON as in step 3. The second prints `401`: the notes need a login. `https://notes.sudde.net/healthz` still answers with the real server's JSON.

## 5. Install the reset script and the sample notes

From a checkout of the repo, on your machine:

```bash
scp scripts/demo-reset.sh you@your.vps:/tmp/
scp -r demo/notes you@your.vps:/tmp/demo-notes
```

On the VPS, make them root-owned, because the timer runs the script as root:

```bash
sudo install -o root -g root -m 0755 /tmp/demo-reset.sh /opt/scribble-demo/demo-reset.sh
sudo rm -rf /opt/scribble-demo/notes
sudo install -d -o root -g root -m 0755 /opt/scribble-demo/notes
sudo install -o root -g root -m 0644 /tmp/demo-notes/*.md /opt/scribble-demo/notes/
rm -r /tmp/demo-reset.sh /tmp/demo-notes
```

Run the first reset by hand:

```bash
sudo /opt/scribble-demo/demo-reset.sh
```

The script stops `scribble-demo`, removes its database, starts it and waits for `/healthz`. Then it logs in with `sn login`: it reads `WEB_TOTP_SECRET` from the environment or from `/opt/scribble-demo/.env`, makes a code with `oathtool`, and keeps the login in a throwaway home folder. If a visitor used the same code first, it tries again 30 seconds later, up to 3 times. Then it creates one note for each `notes/*.md` file, pins "Welcome to the demo", edits "Work log" and "Shell snippets" so that they have a history, and makes and deletes "Old todo" so that the deleted list has a note to undelete.

**Check:** it ends with `demo reset: N notes loaded`, one per file in `demo/notes`. Open `https://demo1.sudde.net/`: the login screen shows the hint and the QR code, a code from the app logs in, and "Welcome to the demo" is at the top.

> The VPS runs its own copies. If `scripts/demo-reset.sh` or `demo/notes` changes in the repo, repeat this step.

## 6. Reset every night

```bash
sudo tee /etc/systemd/system/scribble-demo-reset.service >/dev/null <<'EOF'
[Unit]
Description=Reset the scribble demo

[Service]
Type=oneshot
ExecStart=/opt/scribble-demo/demo-reset.sh
EOF
sudo tee /etc/systemd/system/scribble-demo-reset.timer >/dev/null <<'EOF'
[Unit]
Description=Reset the scribble demo every night

[Timer]
OnCalendar=*-*-* 04:00:00 Europe/Stockholm
Persistent=true

[Install]
WantedBy=timers.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now scribble-demo-reset.timer
```

`Persistent=true` runs a reset that was missed while the VPS was off as soon as it is on again.

**Check:** `systemctl list-timers scribble-demo-reset` shows the next run at 04:00 Stockholm time (printed in the server's time zone). The next morning, `journalctl -u scribble-demo-reset -n 20` ends with `demo reset: N notes loaded`, one per file in `demo/notes`.

## 7. Deploy the demo with each release

[`scripts/deploy.sh`](../scripts/deploy.sh) updates the main server first, and then every [instance](deploy-vps.md#instances) in `/opt/scribble-<name>`, so it finds the demo by itself. It checks the demo on the `PORT` in `/opt/scribble-demo/.env`, and installs `sn` there too, so the reset uses the same release. If the demo doesn't answer after a deploy, only the demo is rolled back, and the deploy fails so that you see it. The other instances keep the new release.

The VPS runs its own copy of `deploy.sh`, which a release does not update. If that copy is older than #248, install the new one once by hand, as in [`deploy-vps.md`, step 2](deploy-vps.md#2-install-the-deploy-script):

```bash
# on your machine
scp scripts/deploy.sh you@your.vps:/tmp/deploy.sh

# on the VPS
sudo install -o root -g root -m 0755 /tmp/deploy.sh /opt/scribble/deploy.sh
rm /tmp/deploy.sh
```

**Check:** deploy the running version again, for example:

```bash
sudo /opt/scribble/deploy.sh v0.0.9
```

The results at the end list `scribble-server: ok` and `scribble-demo: ok`, and the last line is `deployed <tag>`.

## Troubleshooting

- **The demo won't start: `address already in use`.** Another service is on port 8083. Pick a free port and change it in `.env` (`deploy.sh` reads it there), in the nginx site and in the reset's environment (`HEALTH_URL` and `SCRIBBLE_URL`, see the top of `demo-reset.sh`).
- **`no WEB_TOTP_SECRET in the environment or in /opt/scribble-demo/.env` in the reset.** Add `WEB_TOTP_SECRET` to the demo's `.env` (step 2).
- **`oathtool is not installed (apt install oathtool)` in the reset.** Run `sudo apt install oathtool` (step 1).
- **`sn login to http://127.0.0.1:8083 failed` in the reset.** The 3 tries all failed. Visitors may have used each code first: run the reset again. Otherwise check that the demo runs (`systemctl status scribble-demo`) and that the VPS clock is right (`timedatectl`), because codes depend on the time.
- **`no sample notes in /opt/scribble-demo/notes`.** Repeat step 5.
- **`sn: a note titled "…" already exists` in the reset.** Two files in `demo/notes` have the same title (the first line), or the database was not removed. Check that `SQLITE_PATH` is not set in the demo's `.env`: the script removes `scribble-server.db` beside the binary.
- **Visitors are locked out of the web app.** `PUBLIC_DEMO=true` is missing from `.env`: without it, 20 wrong codes in 24 hours lock web login until a restart. Add it, then `sudo systemctl restart scribble-demo`.
- **The login screen has no QR code.** `PUBLIC_DEMO=true` is missing from `.env`, or the binary is older than the release with #175.
