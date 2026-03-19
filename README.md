# SiteHost Module for Caddy

This package contains a DNS provider
[module](https://caddyserver.com/docs/extending-caddy) for
[Caddy](https://caddyserver.com) to manage DNS records in zones hosted by
[SiteHost](https://sitehost.nz). It enables Caddy to use the [ACME DNS-01
challenge](https://letsencrypt.org/docs/challenge-types/#dns-01-challenge) to
obtain TLS certificates for any domain that uses SiteHost for its name servers.

The Caddy-internal name of this module is `dns.providers.sitehost`.

## Installation

A custom build of Caddy is required to use this module because it is _not_
included in official Caddy builds, as is the case for the [Cloudflare
module](https://github.com/caddy-dns/cloudflare) and most others. We recommend
using [xcaddy](https://github.com/caddyserver/xcaddy) for this, as in:

```sh
xcaddy build --with github.com/sitehostnz/caddy-sitehost
```

## Configuration

This module requires two configuration values to function:

1. The numeric ID of a client that has access to the DNS zones you wish to
   manage. In most cases, this is the same client that owns the DNS zones, but
   it may also be a parent of a sub-account.
2. A key for the SiteHost API. For more information on what this is and how to
   obtain one, [refer to our knowledge base
   article](https://kb.sitehost.nz/developers/api).

### Caddyfile Example

```caddyfile
tls {
  dns sitehost {
    client_id  {env.SITEHOST_CLIENT_ID}
    api_key    {env.SITEHOST_API_KEY}
  }
}
```

### JSON Example

To use this module for the ACME DNS challenge, [configure the ACME
issuer](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuers/acme/)
in your Caddy JSON like so:

```json
{
  "module": "acme",
  "challenges": {
    "dns": {
      "provider": {
        "name": "sitehost",
        "api_key": "{env.SITEHOST_API_KEY}",
        "client_id": "{env.SITEHOST_CLIENT_ID}"
      }
    }
  }
}
```
