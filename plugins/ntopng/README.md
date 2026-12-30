# ntopng

Traffic analysis with [ntopng](https://www.ntop.org/) (community edition), from
ntop's own package source for Ubuntu (64-bit Intel/AMD only).

- Install it on the Plugins page of AiSense, from the published list. It asks before adding the source.
- Open Diagnostics, ntopng, then "Open ntopng" (port 3001, HTTPS). First login:
  admin / admin; ntopng asks for a new password at once. Do that right away.
- Choose the cards to watch in the plugin's settings.

To spare the SSD, ntopng keeps its graphs in RAM and saves them to disk once an
hour and when it is stopped. A power cut loses at most the last hour.
"Where the graphs are kept" in the settings can be set to the disk instead.

It runs without root: it may capture packets, and nothing more.
