# uptriva

A command-line client for the [Uptriva](https://uptriva.com) monitoring API.
Manage monitors, incidents, contacts and status pages without opening a browser.

## Install

```sh
go install github.com/uptriva/cli/cmd/uptriva@latest
```

Or grab a binary from the [releases](https://github.com/uptriva/cli/releases) page.

## Getting started

```sh
uptriva auth login
```

It prompts for your token, so no secrets land in your shell history. Tokens come from
the dashboard under Security → API tokens. Scoped tokens (`monitors:write`,
page-restricted) work as you'd expect; the API enforces them server-side.

`UPTRIVA_TOKEN` and `UPTRIVA_API_URL` also work if you'd rather not store a config.

## Commands

```
uptriva monitors list                      monitors as a table
uptriva monitors list --status up --type http
uptriva monitors create --type http --target https://example.com --status-page <id>
uptriva monitors show Website              details, accepts name or id
uptriva monitors pause|resume|delete Website
uptriva monitors update Website --interval 60

uptriva watch                              live status view, refreshes every 10s
uptriva heartbeat "my-cron-job"     push a heartbeat ping

uptriva status-pages list|show|create|delete
uptriva incidents list|create|ack|resolve|update|publish
uptriva maintenance list|create|delete
uptriva contacts list|create|delete        email, slack, telegram, sms
uptriva webhooks list|create|delete|test
uptriva groups list|create|delete

uptriva agents                             fleet status
uptriva agents enroll-token --name ci      enrollment tokens
uptriva agent-events acknowledge|resolve|reopen <id>

uptriva connections                        connection hub (docker, kubernetes, smokeping)
uptriva connections events|logs <name>     observability feeds
uptriva connections docker-stats|kube-metrics <name>
uptriva connections delete <name>

uptriva sla get|targets                    SLA stats
uptriva overview                           account overview
uptriva auth whoami, uptriva auth logout
```

Most commands that take an id also take a name: `uptriva monitors pause Website`
works the same as the UUID. `-o json` works everywhere and pipes into `jq`.

## Security

Self-updates (`uptriva update`) are verified in two layers:

1. The binary is checked against the SHA256 sum in the release's `checksums.txt`
   before anything touches your disk; a corrupt or tampered download is refused.
2. Release artifacts are built in GitHub Actions with [SLSA build provenance](https://slsa.dev)
   attestations and the checksum file is signed with cosign (keyless, sigstore).
   To verify a download yourself:

   ```sh
   cosign verify-blob \
     --signature checksums.txt.sig \
     --bundle checksums.txt.sigstore.json \
     --certificate-identity-regexp "https://github.com/uptriva/cli" \
     --certificate-oidc-issuer https://token.actions.githubusercontent.com \
     checksums.txt
   ```

   `uptriva update` itself currently verifies the checksum (layer 1) but not the
   cosign signature, and both come from the same GitHub release, so the built-in check
   protects against corruption and mirror tampering, not against a compromised
   release pipeline. Run the cosign verification above before installing if you
   need the stronger guarantee.

Hardening in the client itself:

- plain-HTTP API endpoints are refused unless they point at localhost
- all server-controlled strings are stripped of terminal control characters
  before printing (ANSI/OSC injection through monitor names, error messages, …)
- destructive actions require an exact name or unambiguous id; fuzzy substring
  matching never silently picks between multiple monitors
- the token file is written with `0600` permissions under your user config dir
- never pass tokens as command-line flags in shared shells; `uptriva auth login`
  prompts interactively for a reason

## AI agents

[`llms.txt`](llms.txt) documents the command surface, auth model, output
formats and scripting patterns. Point an AI agent at it and it can drive
the CLI correctly.

## Config

Stored at `~/.config/uptriva/config.yaml` (0600). Token and API base URL only;
nothing else leaves your machine.

## Development

```sh
go build ./cmd/uptriva
go test ./...
```

Releases build with GoReleaser on `v*` tags via GitHub Actions.

## License

MIT
