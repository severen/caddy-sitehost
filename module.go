package sitehost

import (
	"errors"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	sitehost "github.com/sitehostnz/libdns-sitehost"
)

type Provider struct{ *sitehost.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.sitehost",
		New: func() caddy.Module { return &Provider{new(sitehost.Provider)} },
	}
}

func (p *Provider) Provision(ctx caddy.Context) error {
	replacer := caddy.NewReplacer()

	p.APIKey = strings.TrimSpace(replacer.ReplaceAll(p.APIKey, ""))
	p.ClientID = strings.TrimSpace(replacer.ReplaceAll(p.ClientID, ""))

	if p.APIKey == "" {
		return errors.New("missing api_key")
	}
	if p.ClientID == "" {
		return errors.New("missing client_id")
	}

	return nil
}

func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			return d.ArgErr()
		}

		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "api_key":
				if !d.NextArg() {
					return d.ArgErr()
				}
				p.APIKey = d.Val()
				if d.NextArg() {
					return d.ArgErr()
				}
			case "client_id":
				if !d.NextArg() {
					return d.ArgErr()
				}
				p.ClientID = d.Val()
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}

	if p.APIKey == "" {
		return d.Err("missing api_key")
	}

	if p.ClientID == "" {
		return d.Err("missing client_id")
	}

	return nil
}

// Verify that the `Provider` struct actually implements Caddy's `Unmarshaler`
// and `Provisioner` interfaces.
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
