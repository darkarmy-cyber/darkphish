---
category: Fixed
version: 0.32.0
---
- Ship `https://www.fsociety.sk/wp-json/darkphish-license/v1`, the canonical address of the licence server, as the default `license.service_url` in `config.json`, `docker/config.json` and the configuration `install.sh` writes, and say in the documents why the host has to be the canonical one. A Professional or Enterprise edition installed over this one keeps `config.json`: it receives its updates through links the licence service builds on that address, and its client refuses a link on another host.
