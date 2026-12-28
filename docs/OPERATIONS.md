# Operations: updates, logs, passwords

[README](../README.md)

## Updates

AiSense asks `vanthoi/AiSense` on GitHub once a day. Nothing is installed until you say so.

- **On the web page:** **System, Updates, Update now**. Only a release signed by the author is accepted. The current version is kept; if the new one does not start properly, AiSense goes back to it by itself and the page shows the update log.
- **By hand** (and once for machines that run 0.22.0 or older, which have no update button yet): download the new release, make a backup (Diagnostics, Backup & restore), then run `sudo ./install.sh` from it. Cards and configuration stay, and it goes back in the same way if it fails.

Sign in again after an update. With two machines (HA), update the secondary first.

## Logs and disk space

- The logs are on **Status, System Logs**; its **Settings** tab shows how much room they take and sets how many days and megabytes are kept. New installations keep 30 days.
- Once a day, rotated logs of Ubuntu and crash reports older than that are removed.
- At 90% of the disk, downloaded packages, all rotated logs and crash reports are removed and the system log is cut to 200 MB. Settings, backups, the previous version and the data of plugins are never removed. If it is still full, the bell tells you.

## Passwords and keys

- The admin password is stored as a one-way hash.
- The PPPoE password, the VPN keys, the Claude API key and password settings of plugins are encrypted (AES-256-GCM) before they are written to disk, saved configurations included. They are never sent to the web page or the assistant. The one exception is the QR code or file of a VPN device, which only an admin can open.
- The encryption key belongs to the machine and is itself protected by `systemd-creds`. Configuration files copied by hand to another machine work there, but these passwords have to be entered again.
- **Backup** (Diagnostics, Backup & restore) creates one file for any machine, encrypted with a password you choose. On the new machine, install AiSense, load the file and enter that password: everything returns, passwords included, and WAN and LAN settings move to the new cards. Without the password the file cannot be opened.
- This protects copies and backups of the AiSense files. It cannot protect against someone who has root on the machine or a copy of the whole disk; use full disk encryption for the latter. The Overview page warns when `sudo` needs no password or SSH accepts passwords.
- A signed-in session works only from the address it was started from. If its cookie is used from anywhere else, it ends at once and this is logged.
