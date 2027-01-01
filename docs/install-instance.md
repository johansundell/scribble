# Installing another instance on the VPS

This guide sets up a scribble server for another person, beside the main server on the same VPS. Each [instance](deploy-vps.md#instances) has its own address, secrets, notes and backups. [`scripts/install-instance.sh`](../scripts/install-instance.sh) does the work.

An instance called `isabel` gets:

| | |
|---|---|
| Folder | `/opt/scribble-isabel`, which only root can open. It holds the server, its `.env`, the notes and the backups |
| systemd service | `scribble-isabel`, which starts on boot |
| Port | the first free one from 8082, on `127.0.0.1` only |
| nginx site | `/etc/nginx/sites-available/scribble-isabel`, with its own certificate and logs |
| Daily backup | `/etc/cron.d/scribble-isabel`, at 03:00 server time |

The server is a copy of the main server's binary, so both run the same version. After that, each release updates the instance too ([`deploy-vps.md`](deploy-vps.md)).

## Before you start

- The main server is set up as in [`install-vps.md`](install-vps.md), with nginx and certbot. certbot has been used on the VPS before, so it has an account.
- The VPS has the version of `deploy.sh` that updates every instance ([`deploy-vps.md`, step 2](deploy-vps.md#2-install-the-deploy-script)).
- The new address, for example `isabel.example.com`, has a DNS `A` record that points to the VPS. If it has an `AAAA` record, that must point to the VPS too.

## Install

Copy the script to the VPS:

```bash
# on your machine
scp scripts/install-instance.sh you@your.vps:/tmp/

# on the VPS
sudo install -o root -g root -m 0755 /tmp/install-instance.sh /opt/scribble/install-instance.sh
rm /tmp/install-instance.sh
```

The VPS runs its own copy. If `scripts/install-instance.sh` changes in the repo, copy it again.

Run it with a name and the address. The name can have `a-z`, `0-9` and `-`:

```bash
sudo /opt/scribble/install-instance.sh isabel isabel.example.com
```

It ends with the address and the setup token:

```text
scribble-isabel is installed.

Address:     https://isabel.example.com
Setup token: 3f1c…
```

Send both to the owner, and send the token privately: whoever has it can log in. The owner opens `https://isabel.example.com/totp-setup`, enters the token, and adds Scribble to an authenticator app. Codes from the app log in to the web app, `sn` and the desktop app.

The token is also in the instance's settings: `sudo grep SETUP_TOKEN /opt/scribble-isabel/.env`. It keeps working after the setup. To replace it, change it there and run `sudo systemctl restart scribble-isabel`.

**Check:** take a first backup by hand. It prints the path of the archive, which must be in `/opt/scribble-isabel/backups`:

```bash
sudo sh -c 'cd /opt/scribble-isabel && ./scribble-server backup'
```

The `cd` matters: the server reads a `.env` in the current folder before its own, so from another instance's folder it could back up that one instead.

The next morning, `journalctl -t scribble-isabel-backup` shows the first scheduled one. The archives are on the same disk as the notes, so copy them off the server too. If the server already [copies its backups to S3](deploy-vps.md#10-copy-the-backups-to-s3), this instance is included.

### News

The instances on the VPS share one line of news, shown under the logo in the web app and at the top of the desktop app's window. Whoever has an instance can set it with `sn news "Pizza on Friday"`, or in File → News… in the desktop app. It shows for 5 days, or until someone replaces or removes it. It is in `/var/lib/scribble/news`, and the server creates that folder.

To show who posted the news, add `NEWS_NAME` to the instance's `.env`, for example `/opt/scribble-isabel/.env`:

```sh
NEWS_NAME=Isabel
```

Then run `sudo systemctl restart scribble-isabel`. For the main server, change `/opt/scribble/.env` and restart `scribble-server`.

To keep the news in another file, set `NEWS_FILE` to the same path in every instance. An empty `NEWS_FILE=` turns the news off for that instance.

**Check:** `sn news "Hello"` prints the news with the name and the time, and the web app of each instance shows it after a reload. `sn news --clear` removes it.

### If it fails

- **`nothing was changed`.** The script checks the name, the address and the server before it starts. The line above says what is wrong, for example that the name or the address is already in use.
- **`FAILED: …`.** The line names the step that failed, with the error above it. The script has removed what it had added, so fix the cause and run the same command again. If something could not be removed, the script lists it.
- **The certificate fails.** Usually DNS does not point to the VPS yet: check with `dig +short isabel.example.com`. Let's Encrypt allows only a few failed attempts per hour, so check before you try again. A certificate that was already issued is kept, and used the next time. If you give up instead, remove it with `sudo certbot delete --cert-name isabel.example.com`.

## Restore a backup

List the archives, and put the one you want in `ARCHIVE`:

```bash
sudo ls /opt/scribble-isabel/backups

NAME=isabel
ARCHIVE=/opt/scribble-$NAME/backups/scribble_20261019T030000Z.db.gz
sudo systemctl stop scribble-$NAME
sudo sh -ec '
  cd "$1"
  trap "rm -f scribble-server.db.restore" EXIT
  gunzip -c "$2" > scribble-server.db.restore
  if [ -f scribble-server.db ]; then
    cp -p scribble-server.db scribble-server.db.before-restore
  fi
  mv scribble-server.db.restore scribble-server.db
  rm -f scribble-server.db-wal scribble-server.db-shm
' sh "/opt/scribble-$NAME" "$ARCHIVE"
sudo systemctl start scribble-$NAME
```

A damaged archive stops the restore before the notes are touched. Otherwise the notes from before the restore are in `scribble-server.db.before-restore`. The [README](../README.md#backups) says more about backups.

**Check:** `curl -s -H 'Accept: application/json' https://isabel.example.com/healthz` prints `"dbStatus":"OK"`, and the notes are the ones you expect.

## Remove an instance

This deletes the notes and their backups on the server. Archives already [in S3](deploy-vps.md#10-copy-the-backups-to-s3) stay until the bucket's lifecycle rule removes them. Take a last backup and copy it to a safe place first:

```bash
NAME=isabel
DOMAIN=isabel.example.com

sudo sh -c "cd /opt/scribble-$NAME && ./scribble-server backup && cp backups/*.db.gz /root/"
```

Then remove the site, the certificate, the service and the folder, in this order:

```bash
sudo rm /etc/nginx/sites-enabled/scribble-$NAME /etc/nginx/sites-available/scribble-$NAME
sudo nginx -t && sudo systemctl reload nginx
sudo certbot delete --cert-name $DOMAIN

sudo systemctl disable --now scribble-$NAME
sudo rm /etc/systemd/system/scribble-$NAME.service /etc/cron.d/scribble-$NAME
sudo systemctl daemon-reload
sudo rm -r "/opt/scribble-${NAME:?}"
```

Its logs stay in `/var/log/nginx/$DOMAIN.*.log`. Remove the DNS record too.

**Check:** `systemctl status scribble-isabel` says that the unit could not be found, and the other addresses still work.
