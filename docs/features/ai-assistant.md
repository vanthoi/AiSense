# AI assistant

[All features](../FEATURES.md) · [Tiếng Việt](ai-assistant.vi.md)

**Menu:** System, AI assistant.

The assistant is **optional**. Without an API key nothing is sent anywhere and the firewall has all its features. With a key, the AI still only **reads and drafts proposals**; the administrator applies them.

## Turning it on

1. Click **Provider**, choose Claude (Anthropic), ChatGPT (OpenAI) or Gemini (Google) and paste your API key. The page shows **How to get an API key** with the link of each company.
2. Choose the model in the box beside Send (the list comes from the provider).
3. Type your question in your own words and **Send**. The first time, each user has to read **What the assistant sees and can do** and click **Agree and send**. **What is sent to the AI?** shows it again at any time.
- The key is stored encrypted, never shown again, and can be removed. Use a separate key for AiSense with a spending limit; the provider charges you.

## What to ask

- "Why can't 192.168.1.50 reach port 8080?"
- "Did anyone scan ports from the Internet last night?"
- "Make a guest network that reaches only the Internet, not the inside."
- "Forward port 443 to 192.168.1.20, only for one address of our company."

## From a question to a real change

1. The AI reads what the question needs; the page shows what it is doing (reading the configuration, searching the logs…).
2. It drafts a **proposal**: title, explanation and risks, each operation, and **What changes exactly** (old → new value, worked out by AiSense from the settings, not from what the AI says), with the warnings of AiSense.
3. You click **Preview** (into the draft), **Ignore** or **Delete**. Passwords that are needed you type yourself; the AI never learns them.
4. The matching page opens. Click **Apply**, try the network, and only then **Keep this configuration**. If you do not, the old one comes back.

## What the AI can read

|The AI can read|Which is|
|---|---|
|Configuration|Cards and interfaces, aliases, rules, NAT, DHCP, DNS, routing, VPN and the other settings it may change|
|State|Addresses, CPU, RAM, connection count, rule check results, changes made from outside|
|Internet lines|State, pinged addresses, delay, loss|
|Information about machines (**asks first**)|Names, IP and MAC addresses, makers, speed, traffic|
|Connections (**asks first**)|Firewall log (at most 200 lines at a time), VPN devices and sites|
|Plugins|Name, state and settings, without password fields|
- It reads only while answering what you sent, and only what it needs.
- Rows marked **asks first** tell about people: when a question needs one, a form says what would be sent. A yes holds for the conversation; after a no the AI answers without it.
- **Removed before sending:** passwords, the PPPoE account, API keys, tokens, private and shared keys of VPNs, DDNS update addresses.
- **Still sent:** IP addresses (your public one too), MAC addresses, device names, domain names, user names and the descriptions you typed.

> The data goes straight from your firewall to the company you chose, under its terms; nothing goes to the author of AiSense or anyone else. Do not type passwords into the question. Where information must not leave the network, do not turn the assistant on.

## What it can and cannot do

|Task|AI|
|---|---|
|Draft changes to networks, VLAN, Wi-Fi, DHCP, DNS, rules, NAT, VPN, several WANs, bandwidth limits, address blocking…|Proposes only|
|Apply or keep a configuration by itself|No|
|Run commands on the machine|No|
|Administrator accounts, web access, SSH, scheduled commands, certificates, update source|Cannot change|
|Plugins|Only says what to set|
- Log lines and host names can be written by an attacker to mislead an AI. That is why it cannot act by itself; read **What changes exactly** before you apply.
- The AI can be wrong. Take a proposal as the opinion of a helper, not as a verdict.

## The conversation

- There is one conversation for the machine: other administrators see it, and view-only users can read it but not ask.
- It is not written to disk: restarting the service, **New conversation** or another provider ends it.
