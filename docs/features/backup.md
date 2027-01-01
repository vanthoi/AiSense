# Backup and restore

[All features](../FEATURES.md) · [Tiếng Việt](backup.vi.md)

**Menu:** Diagnostics, Backup & restore; Services, Auto backup.

- **One file** for this machine or a new one, encrypted with a password you choose: settings, users, saved passwords and plugins with their settings. On a new machine, install AiSense, load the file, enter the password; WAN and LAN move to the new cards.
- The backup also holds the names and kinds you gave devices, blocks, and the settings of Sites and apps (not the counted figures).
- It also holds the vouchers of the captive portal. A backup of an older version loads into a newer one.
- **Auto backup** of the core settings (not plugins) whenever something changed. A settings file damaged by a power cut is restored at start.
- **Copies elsewhere:** after each change or daily, to SFTP or WebDAV (NAS, Nextcloud), a Windows share, FTP/FTPS, Google Drive, OneDrive, Dropbox, S3 (through `rclone`) or e-mail.
- **Import from pfSense:** [what is imported](../PFSENSE.md).
- **Reset rules and services** to those of a new installation; cards, users, SSH and VPN stay.
