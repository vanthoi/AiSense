# Contributing to AiSense

## Language of the source

Code, comments, messages, logs and documents are written in **English**. Translations live outside the code. `make test` fails if source text is not English or a translation has the wrong placeholders. Text without a translation is simply shown in English, so you do not need to know Vietnamese to contribute; `make i18n` lists what is still to be translated.

## Messages

| Where | Write | Example |
|---|---|---|
| Web page | `t('text', values...)` with `{0}`, `{1}` for the parts that vary | `t('Edit {0}', i.name)` |
| Web page, text that came from the server | `ts(text)` | `notice(ts(S.message))` |
| Go, errors and logs | plain English, nothing else to do | `fmt.Errorf("card %q not found", s)` |
| Go, command line output | `say(format, ...)`, `sayln(text)` | `say("Moved %s to %s\n", a, b)` |
| Install script | `t "text"` | `die "$(t "run this with sudo")"` |

To translate it, add the text to `internal/i18n/vi.json`. A Go `%s`, `%d`, `%q` or `%w` becomes `{0}`, `{1}`... in order:

```json
"card {0} not found": "không tìm thấy card {0}"
```

Write whole sentences. Do not join translated fragments: word order differs between languages.

The API and the logs always speak English. Text is translated only when it is shown, so each browser can use its own language.

## Adding a language

1. Copy `internal/i18n/vi.json` to, for example, `fr.json` and translate the right-hand side.
2. Add `"fr": "Français"` to `Languages` in `internal/i18n/i18n.go`, and `fr` to the check in `deploy/install.sh`.
3. Run `make test`, then `make i18n` to see what is left. You can start with a partial translation.

## Users

There is one list of accounts for everything, in `internal/users`. A new service that asks for a user name and password adds a line to `users.Services`, which makes it appear on the Users page, and calls `Store.Check(name, password, service)`. It must not keep its own accounts or read the file.

## Secrets

Any password, key or token that must be readable later is stored with `secret.Seal` and read with `secret.Open`, never in plain text. Passwords that only need to be checked are hashed with `users.Hash`. New settings that matter after a hardware failure belong in `backup.Content`.

## Dependencies

Prefer what Ubuntu already ships. Another package needs a good reason and must be widely used, maintained and in the official Ubuntu archive. List every external program in `internal/deps/deps.go`; the installer checks that list and asks before installing. A test fails if the code runs a program that is not listed.

## Tests

`make test` and `make e2e` must pass. Changes to generated rules or network files need a test with real packets in `test/e2e.sh` or a check on a real machine.
