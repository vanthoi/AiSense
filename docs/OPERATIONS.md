# Operations: updates, logs, passwords

[README](../README.md)

## Updates

AiSense asks `vanthoi/AiSense` on GitHub once a day. Nothing is installed until you say so.

- **On the web page:** **System, Updates, Update now**. Only a release signed by the author is accepted. The current version is kept; if the new one does not start properly, AiSense goes back to it by itself and the page shows the update log.
- **By hand** (and once for machines that run 0.22.0 or older, which have no update button yet): download the new release, make a backup (Diagnostics, Backup & restore), then run `sudo ./install.sh` from it. Cards and configuration stay, and it goes back in the same way if it fails.

Sign in again after an update. With two machines (HA), update the secondary first.

## Updates of Ubuntu

Ubuntu's security fixes install **by themselves**. Other updates (libraries, bug fixes) are installed by the administrator: **System, Updates, Update Ubuntu**. To have both happen by themselves, tick **Install the other updates of Ubuntu by themselves too** and **Apply**; this is **not recommended**, as an update at a busy time, or a faulty library, can slow or stop the firewall. The machine is never restarted by itself.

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

## Remove AiSense
There are two ways. Both remove the program, its services and its firewall rules; they differ in whether **your settings stay**.
|You want to|Use|
|---|---|
|Drop AiSense for good, give the machine back to Ubuntu, leave no passwords or settings behind|Clean removal (`--purge`)|
|Take it off for a while and install it again on this machine with the same settings|Removal keeping settings (`--keep`)|
|Move to another machine|Download a backup first, then remove cleanly from the old one|
> To **upgrade** or repair you do not need to remove anything: run `sudo ./install.sh` of the newer version over it, or update from the web page.


### Before you start (both ways)
1. Sit at the machine, or open its console (virtual machine, IPMI). After removal **the machine's IP address may change**, and an open SSH session or web page will not reconnect.
2. If the machine is the firewall of a whole network, put the replacement in place first: after removal and a restart the inside network gets no addresses and no Internet through this machine.
3. In **Diagnostics › Backup & restore**, download a **backup file** to your computer and note its password. Do this even if you mean to keep the settings.
4. Find the unpacked package folder (`aisense-X.Y.Z-linux-amd64`). If it is gone, download **the version that is running** from the [Releases page](https://github.com/vanthoi/AiSense/releases); `aisense version` tells which.

### Clean removal
1. Go to the package folder and run:
```
cd aisense-X.Y.Z-linux-amd64
sudo ./uninstall.sh --purge
```
2. Wait for the line saying it was removed with its settings, accounts and logs.
3. If you are connected by SSH, **do not close this session**: open a second one and check that you can sign in.
4. Restart:
```
sudo reboot
```
5. Sign in again (the address may differ; see the machine's screen or your modem) and check that nothing of AiSense is left:
```
command -v aisense
systemctl list-units --all 'aisense*'
sudo nft list tables
ls -d /etc/aisense* /var/lib/aisense* /etc/ssh/aisense 2>/dev/null
```
As it should be: the first and the last command print nothing, the second lists 0 units, and no table is named `aisense`.

6. Optional: remove the Ubuntu packages that AiSense or a service installed. Only remove what **nothing else uses**. `/var/log/apt/history.log` shows what was added (without Internet at install time, `/var/log/dpkg.log`):
```
sudo apt remove dnsmasq
sudo apt remove suricata unbound openvpn keepalived conntrackd snmpd
sudo apt autoremove
```
The second line only gives examples of service packages; leave out what your machine does not have.
> Do **not** remove `nftables`, `chrony`, `netplan.io`, `systemd` or `openssh`: they are part of Ubuntu.


7. Optional: delete the unpacked folder, the `.tar.gz` file, and `~/.ssh/authorized_keys.before-uninstall` if there is one (once you are sure you can sign in).
- Ubuntu's system log still holds the lines AiSense wrote. To erase them: `sudo journalctl --rotate && sudo journalctl --vacuum-time=1s`; this erases **all** old system log entries, not only AiSense's.

### Removal keeping settings
1. Go to the package folder and run:
```
cd aisense-X.Y.Z-linux-amd64
sudo ./uninstall.sh --keep
```
2. Wait for the line saying it was removed and its settings are still in `/etc/aisense` and `/var/lib/aisense`.
3. On SSH, open a second session and sign in to check, then `sudo reboot`.

What is kept:
|Place|Holds|
|---|---|
|`/etc/aisense`|The configuration (cards, VLANs, rules, NAT, VPNs, services), accounts and passwords, the encryption key, the certificate of the web page|
|`/var/lib/aisense`|Configuration history, AiSense's logs, collected figures|
|`/var/lib/aisense-plugins` and the folders `/var/lib/aisense-*`|Installed plugins and their data|
> These folders hold passwords and keys. Remove cleanly if the machine goes to somebody else.


### Install again after keeping settings
1. Use a package of **the same or a newer version**, on the same machine, without reinstalling Ubuntu (the key that opens the passwords belongs to this Ubuntu installation):
```
cd aisense-X.Y.Z-linux-amd64
sudo ./install.sh
```
2. The installer asks **whether to use the earlier settings again**. Answer `y` (or Enter). With `n` they are moved aside to `/etc/aisense.old-<date>` and you get a new installation.
3. `sudo reboot`, then sign in at the old address with the old password.
- With all the network cards still there, everything stays as it was: cards, VLANs, bridges, rules, services, plugins, and no card is asked for (from version 0.22.5).
- With a card missing or replaced, the installer asks for the cards again. Rules, aliases, DHCP and the password are kept, but **VLANs and bridges are dropped** and must be made again; if a rule still points at an interface that is gone, the installer reports it and stops. In that case answer `n` at step 2 (or run it again and install anew), then restore your backup.

### What is left and what is gone
|Part|After removal (both ways)|
|---|---|
|AiSense's services, nftables rules and system account|All removed|
|Network|Back to the netplan settings from before the installation. The machine's address may differ, the LAN gets no DHCP and no Internet through this machine|
|SSH|As Ubuntu had it. The keys AiSense accepted are written back to `~/.ssh/authorized_keys`; an earlier file is kept beside it with `.before-uninstall` (from version 0.22.5)|
|Ubuntu packages added for it (dnsmasq, Suricata…)|Still on the machine (dnsmasq and Suricata turned off)|

