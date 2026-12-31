# Operations: updates, logs, passwords

[README](../README.md)

## Updates

AiSense asks `vanthoi/AiSense` on GitHub once a day. Nothing is installed until you say so.

- **On the web page:** **System, Updates, Update now**. Only a release signed by the author is accepted. The current version is kept; if the new one does not start properly, AiSense goes back to it by itself and the page shows the update log.
- **By hand** (and once for machines that run 0.22.0 or older, which have no update button yet): download the new release, make a backup (Diagnostics, Backup & restore), then run `sudo ./install.sh` from it. Cards and configuration stay, and it goes back in the same way if it fails.

Sign in again after an update. With two machines (HA), update the secondary first.

## Logs and disk space

- To spare the SSD, the log of DNS and DHCP is kept in memory and saved to disk once an hour and at shutdown; a power cut loses at most that hour. Sign-ins over SSH and commands run as root also go to a file of their own, forced to disk at once.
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

## Network cards

Cards get the fixed names `wan0`, `lan0`, `opt1`... tied to their MAC addresses by `/etc/systemd/network/10-aisense-*.link`, so moving a card to another slot does not mix up WAN and LAN. Existing netplan files are moved to `/var/lib/aisense/netplan-backup`. To replace a card or change roles, run `sudo aisense setup` again, then `sudo update-initramfs -u && sudo reboot`.

**Management card (recommended, needs 3 cards):** `mgmt0` always accepts SSH and the web page and never becomes the default route. Automatic assignment picks the card carrying your SSH session if another card reaches the Internet; or use `--mgmt ens34`. Because it takes no default route, it can only be reached from machines on its own network.

## Sites and apps

Status, Monitoring, the **Sites and apps** tab shows how much data and time each device spends on which sites and apps, and how often it visits them; Status, Monitoring, **Devices** shows the devices live. Sites and apps is off until an administrator turns it on, and only an administrator sees it. AiSense listens to the DNS of your networks and counts bytes; it sees domain names and IP addresses but not page links or contents, and keeps only sums by day and hour. A site or app can also be blocked for one device at chosen times (not for a device behind a VPN; a device with private DNS is still recognised from the site name its HTTPS connections say, except over QUIC). The bell warns when a device sends unusually much, which can point to an infected one (1 to 31 days, your choice). A device with private DNS or a VPN shows as not identified, and addresses shared by several services can be put under the wrong one. Tell the people concerned and follow the law where you are.

## AI assistant

Enter an API key of Claude, OpenAI or Google with the **Provider** button on the AI assistant page. For Claude, the default model is `claude-opus-5-6` (it requires 30-day data retention at Anthropic); change it with `AISENSE_MODEL` in `/etc/aisense/aisense.env`. Everything else works without a key.

Before their first question each user is shown what follows and has to agree; the **What is sent to the AI?** button shows it again.

- The assistant works only when you press Send. It gives nobody a way into your firewall.
- It changes nothing by itself and runs no commands: it drafts a proposal, and only your Apply puts it into effect. It cannot change accounts, web access, SSH, scheduled commands, certificates, the update source or plugins.
- To answer you, the provider you chose receives your question and what the assistant looks up: network and firewall settings, plugin settings, the state of the machine and the firewall log.
- Removed before sending: passwords, the PPPoE account, API keys, tokens and VPN keys. A plugin setting is left out only if the plugin declares it as a password.
- IP addresses, MAC addresses and device names are still sent, so that it can answer. Do not type passwords into the question.
- Nothing is sent to the author of AiSense. The provider handles what it receives under its own terms.

## Languages

English is the default. Pick another language on the web page; each browser remembers its own. On the command line use `--lang vi` with the installer or put the variable after `sudo`: `sudo AISENSE_LANG=vi aisense nics`. Logs on the machine are always in English and are translated when the page shows them.

## Removing AiSense

Removing AiSense: in the unpacked package folder (download the same version again if it is gone) run `sudo ./uninstall.sh`. It asks whether to delete the settings too. `--purge` deletes everything, `--keep` keeps them for a later install. Restart the machine afterwards.

## What stays and what goes

|Part|After removing|
|---|---|
|Services, nftables rules and system accounts of AiSense|All removed|
|Network|Back to the netplan files from before. **The address of the machine may differ**, the LAN gets no DHCP and no Internet through it|
|SSH|As Ubuntu had it. Keys accepted in AiSense are written back to `~/.ssh/authorized_keys`; the old file stays beside it, ending `.before-uninstall` (from 0.22.5)|
|Settings, accounts, logs|Kept in `/etc/aisense` and `/var/lib/aisense`, unless you choose to delete them|
|Ubuntu packages that were added (dnsmasq, chrony, Suricata…)|**Stay** on the machine (dnsmasq and Suricata turned off). To remove: `sudo apt remove name`|

> Before removing: have a screen and keyboard or a console at hand, and download a backup if you may come back. If it is the firewall of your network, put the replacement in first.
