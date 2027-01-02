# AiSense plugin standard (API 1)

English | [Tiếng Việt](PLUGIN.vi.md)

A plugin is a separate program that talks to AiSense through a socket. It can be written in any language. AiSense refuses packages that do not follow this standard, both when checking and when installing.

## Getting started

Copy `examples/plugin-hello` (it comes with the download), edit `plugin.json` and `run`, then:

```bash
aisense plugin check ./my-plugin    # checks the standard
aisense plugin pack ./my-plugin     # creates my-plugin-1.0.0.aisense.tar.gz and its .sha256
```

Create a release on GitHub and attach both files. Users only paste `https://github.com/you/my-plugin` into the Plugins page. While developing, use **Choose a file** to install a package you have not released.

A release has one `*.aisense.tar.gz` file. If the plugin is compiled for each kind of machine, use `pack --arch amd64` and `pack --arch arm64`: AiSense picks the one that fits.

## Package contents

| File at the top level | Required | Content |
|---|---|---|
| `plugin.json` | Yes | Manifest, see below |
| `run` | Yes | Executable, started by AiSense without arguments |
| `README.md` | Yes | What the plugin does and how to use it |
| Other files | No | At most 64 MB packed and 256 MB unpacked, no links |

## plugin.json

| Field | Meaning |
|---|---|
| `api` | API version: `1` |
| `id` | Lowercase letters, digits, hyphens. Never changes between versions |
| `name`, `description`, `author` | Shown to the user |
| `version` | Like `1.2.3`, raised with every release |
| `min_core` | Oldest AiSense it works with, like `0.1.0` |
| `max_core` | Optional. Newest supported version: `0.2` means every 0.2.x |
| `homepage` | Empty or `https://…` |
| `permissions` | Permissions needed, see below. Ask only for what you really use |
| `settings` | List of `{key, label, type, default, options}`; `type`: `text`, `password`, `check`, `select` |
| `translations` | Optional, needs `min_core` of at least `0.3.0`. See below |

Unknown fields are refused. When AiSense is updated to a version outside `min_core` to `max_core`, the plugin is **blocked automatically**. Its data stays, and it runs again once a suitable version of the plugin is installed.

## Languages

Write every text in **English**, in `plugin.json` and at run time. Put translations in `translations`, keyed by the English text:

```json
"translations": {"vi": {"Blocked packets": "Gói bị chặn", "Block {0}": "Chặn {0}"}}
```

`{0}`, `{1}` stand for the parts that vary. AiSense translates the name, description, settings, page and proposals into the language of whoever is looking; anything without a translation is shown in English.

## API

HTTP and JSON over the Unix socket named in the environment variable `AISENSE_SOCKET`. Open a new connection for each call, because the socket is recreated when AiSense restarts. Errors return a status other than 200 and `{"error": "…"}`.

| Call | Permission | Result |
|---|---|---|
| `GET /v1/info` | none | AiSense version, API, the plugin's permissions |
| `GET /v1/settings` | none | Setting values, all strings. The plugin is restarted when the user changes them |
| `PUT /v1/page` | none | Replaces the plugin's page |
| `GET /v1/status` | `status` | CPU, RAM, network cards, addresses |
| `GET /v1/config` | `config` | Running interfaces, aliases, rules, port forwards, without passwords |
| `GET /v1/logs?minutes=60&action=block&src=&dst=&limit=200` | `logs` | Firewall log, newest first |
| `POST /v1/proposals` | `propose` | Sends a proposal `{title, explanation, operations}` |
| `GET /v1/proposals` | `propose` | This plugin's proposals and their state: `open`, `approved`, `rejected` |

The `network` permission lets the plugin use the network. Without it the plugin has no network at all.

A **page** is a list of blocks that AiSense draws; HTML is not accepted:

```json
{"blocks": [
  {"type": "heading", "text": "…"}, {"type": "text", "text": "…"}, {"type": "notice", "text": "…"},
  {"type": "stats", "items": [{"label": "…", "value": "…"}]},
  {"type": "table", "columns": ["A", "B"], "rows": [["1", "2"]]}
]}
```

A **proposal** uses the operations `add_rule`, `delete_rule`, `set_rule_enabled`, `set_alias`, `delete_alias`, `add_port_forward`, `delete_port_forward`; see the sample plugin. A plugin cannot apply changes: the admin approves them into the draft and then applies it. At most 10 proposals can wait for approval.

## Runtime environment

- Its own user, no root, no write access to the system. Keep data in the directory named in `STATE_DIRECTORY`; it is deleted when the plugin is removed.
- At most 256 MB of RAM, half a CPU core, 64 processes.
- Print to stdout or stderr to log; read it on the Logs page under the plugin's name.
- After a failed exit it is restarted in 10 seconds. After 10 failures within 5 minutes it stays stopped and shows **Failed**.
- Call AiSense at least once every 5 minutes, or it shows **Not responding**.
- Refused calls (missing permission, wrong format) appear on the Plugins page to make errors easy to find.

## Added in AiSense 0.22.0 (needs `min_core` 0.22.0)

- `menu`: the group the page is listed in: `system`, `interfaces`, `firewall`, `services`, `vpn`, `status`, `diagnostics`. Empty: **Plugin pages**.
- `icon`: `page`, `pulse`, `chart`, `net`, `wall`, `users`, `log`, `lock`, `dns`, `alert`, `stream`.
- `packages`: up to 8 packages, installed from the apt sources of the machine once the admin accepts; their services are turned off, the plugin runs the programs itself. Removing the plugin keeps them.
- `memory_mb`: 64 to 4096, 256 by default.
- Permission `capture`: read all traffic (CAP_NET_RAW) and use the network, without root.
- Permission `root`: full rights. The admin is warned and confirms twice.
- Permission `routing` (needs `root` and `min_core` 0.22.1): AiSense lets OSPF in on the cards, and TCP port 179 from the neighbours, named in the plugin's settings `ospf`, `ospf_cards`, `bgp` and `bgp_neighbors` ("address AS, …"). See the `frr` plugin.
- Page: `tabs` (`[{"title","blocks"}]`) instead of `blocks`; a `link` block (`text`, `port`, `path`, `tls`) to a web page of this machine; table `keys` and `actions` (`id`, `label`, `confirm`), fetched with `GET /v1/actions`.
- Permission `filter` (needs `network` and `min_core` 0.22.7): `GET /v1/devices` lists the devices of the network and the VPN (`name`, `mac`, `ips`, `vpn`); `PUT /v1/filter` with `{"port": 5300-5399, "devices": [MAC or IP], "cut": [...]}` sends the DNS of `devices` to that port of the plugin and cuts `cut` off the Internet. It stays until the plugin changes it, is switched off or removed, and is not part of a backup. The page of such a plugin is for administrators only.
- Block `form` (`min_core` 0.22.7): `{"type":"form","id","key","text","submit","fields":[{"key","label","type","value","help","options":[{"value","label","icon"}]}]}`, opened by a button as a dialog. Types: `text`, `lines`, `check`, `time`, `many`. `GET /v1/actions` returns `values`; `lines` are joined by newlines, `many` by commas. `icon` names an entry of the page's `icons` (SVG in base64, drawn in the text colour).
- Log levels: start a line with `<3>` for an error, `<4>` for a warning.
- `repository` (`url`, `paths`, `key`) with `packages`: an apt repository without components ("deb URL path/") outside Ubuntu, its signing key shipped in the package. The admin confirms; its packages rank below Ubuntu's; it is removed with the plugin.
- Setting type `cards`: the admin ticks network cards; the value is device names separated by commas. An empty value shows the `lan*` cards ticked: a plugin must use those when none are chosen.
- A list of plugins: `aisense plugin catalog <directory of packages> <https address of them>` writes `plugins.json`; put it at the top of a repository and enter `owner/repository` as "Plugin list" on the Plugins page.
