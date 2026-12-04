---
category: Changed
version: 0.30.0
---
- The licensing client declares the `artifact_sig_url` and `paid_sig_url` response fields, which the licensing service will attach to the paid-artifact offer for Professional and Enterprise licenses. The Community edition does not act on them. Clients reject responses with a field they do not know, so every edition has to declare a new field before the service sends it; a Community installation that holds such a lease would otherwise stop activating and refreshing. No behavior changes until the service starts sending the fields.
- The licensing client names its process architecture in the `X-DarkPhish-Architecture` request header of every activation and refresh. The licensing service offers the signed paid release bundle only to a client that names its architecture, and a service that does not know the header answers as before, so this may ship in either order. The Community edition does not act on the offer.
