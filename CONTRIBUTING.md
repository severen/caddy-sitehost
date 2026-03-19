# Contributing

Hi! Thanks for taking an interest in this project; we appreciate all
contributions, no matter how big or small. So that your experience as a
contributor is as frictionless as possible, please make sure to:

1. **Write commit messages according to the [Conventional
   Commits](https://www.conventionalcommits.org/en/v1.0.0/) system.** For the
   impatient, this means that your commits should look something like:
   ```text
   fix: prevent racing of requests

   Introduce a request ID and a reference to latest request so that responses
   other than from the latest request can be dismissed. Also, remove timeouts
   which were used to mitigate the racing issue but are obsolete now.
   ```
   Note that the summary line includes a prefix with the type of change that is
   being made (other common types are `feat:`, `refactor:`, `docs:`, and
   `chore:`) and is written in the imperative tense with no full stop. The
   commit body then expands on the summary and should explain the motivation
   behind the change.
2. **Discuss substantial changes in an issue before submitting a pull request.**
   Doing so gives us a chance to determine whether we believe the proposed
   changes are something that belongs in the project and avoids us potentially
   rejecting a pull request you have put a lot of effort into, which feels bad
   for both parties involved. For bug fixes, typo corrections, documentation
   updates, small features, and so on, feel free to fire away!

## Prerequisites

The following tools are required to work on this project:

- [Go](https://go.dev/dl/)
- [xcaddy](https://github.com/caddyserver/xcaddy)

If you're on a Linux or macOS system, your package manager (eg. apt, pacman, or
homebrew) likely already has packages for these. If not, visit the links above
for further installation instructions.

## Building

As with any other standard Go project, this project can be built by running `go
build`. However, this will _not_ produce a Caddy binary that includes this
module. For that, we recommend using `xcaddy` and pointing it to your working
copy so local changes are picked up:

```sh
xcaddy build --with github.com/sitehostnz/caddy-sitehost=.
```

This will output a `caddy` binary in the current directory that can be used for
testing this module's functionality. The `=.` suffix tells `xcaddy` to
substitute the published module path for the current directory via a `replace`
directive. Omit it (as in the README) to build against the version published on
GitHub.

### Building against a local copy of the SiteHost libdns provider

This module is a straightforward wrapper around the [SiteHost libdns
provider](https://github.com/sitehostnz/libdns-sitehost/), which does all the
heavy lifting of actually managing DNS records via the SiteHost API. Because of
this, there's a fair chance you may end up developing changes that span both
repositories, in which case you can build against your local changes by adding
an extra `--with` flag to `xcaddy`:

```sh
xcaddy build \
    --with github.com/sitehostnz/caddy-sitehost=. \
    --with github.com/sitehostnz/libdns-sitehost=../libdns-sitehost
```

Adjust `../libdns-sitehost` to match the path of your local clone if it lives
elsewhere on your file system.

## Testing

### Unit Tests

There are unit tests covering Caddyfile parsing and provisioning that can be run
with `go test`. These do not make any network calls, so no credentials are
required.

### End-to-end Testing

For exercising the ACME DNS-01 challenge against a real SiteHost account, you
may use `Caddyfile.example.test` as a starting point:

1. Copy the example to `Caddyfile.test` (which is gitignored so your edits
   stay local) and replace `example.org` with a domain in your SiteHost
   account. To test the nearest-zone lookup, use a setup such as
   `example.org` and `bar.baz.example.org` being separate DNS zones.
2. Export your SiteHost client ID and API key:
   ```sh
   export SITEHOST_CLIENT_ID=your-client-id
   export SITEHOST_API_KEY=your-api-key
   ```
3. Build Caddy with this module (see above) and run it against the test
   Caddyfile:

   ```sh
   ./caddy run --config Caddyfile.test
   ```

Watch the logs for successful DNS-01 challenges. There is no need to actually
serve traffic; the goal is to confirm the provider can create and delete the
`_acme-challenge` records that the ACME server expects. Let's Encrypt's staging
environment is used so that repeated runs do not hit production rate limits.

## Licence

By contributing to this project, you agree that your contributions will be
licensed under the [MIT Licence](LICENSE).
