# git-leak-check

**Have you accidentally leaked your private e-mail or IP address through Git commits?**

`git-leak-check` scans the public commit history of any GitHub user and reports every e-mail address found (classified by risk level) plus any IP addresses exposed in commit messages. Run it on your own account before a job interview or open-source contribution to make sure nothing private is exposed.

```
  git-leak-check  —  scanning @torvalds
  checking commit history for exposed e-mail and IP addresses

  EMAIL                               NAME(S)       CLASS       COMMITS  FIRST SEEN IN
  ────────────────────────────────────────────────────────────────────────────────────
  alice@gmail.com                     Alice Dev      ⚠  leaked    42       my-project
  12345+alice@users.noreply.github.com  Alice Dev    safe          18       dotfiles
  dev@acme.io                         Alice Dev      info           7       work-repo

  3 unique address(es) found —  1 potential leak(s)  ·  1 safe (noreply)

  IP addresses found in commit messages

  IP ADDRESS       CLASS       COMMITS  FIRST SEEN IN
  ──────────────────────────────────────────────────────
  203.0.113.42     ⚠  public   3        my-project
  192.168.1.10     private     1        dotfiles

  2 unique IP address(es) found —  1 public  ·  1 private/reserved
```

---

## Features

| Feature | Detail |
|---|---|
| **Full repo scan** | All public repos, paginated automatically |
| **Smart classification** | `safe` · `⚠ leaked` · `info` |
| **Private provider detection** | gmail, protonmail, icloud, gmx, web.de, t-online, posteo, tutanota, … |
| **IP-address detection** | Scans commit messages for IPv4/IPv6 addresses; flags publicly routable ones |
| **Concurrent** | Worker-pool (default 5 parallel requests) |
| **Rate-limit aware** | Reads `X-RateLimit-*` headers; auto-pauses before hitting the wall |
| **JSON output** | Machine-readable with `--json` |
| **Fix instructions** | Printed automatically when leaks are found |

---

## Installation

### Go install (recommended)

```bash
go install github.com/oscarala/git-leak-check@latest
```

### Build from source

```bash
git clone https://github.com/oscarala/git-leak-check
cd git-leak-check
make build          # → bin/git-leak-check
```

---

## Usage

```
git-leak-check <github-username> [flags]

Flags:
      --commits-per-repo int   Maximum commits to inspect per repository (default 30)
      --include-forks          Include forked repositories
      --json                   Output results as JSON
      --token string           GitHub Personal Access Token (or set $GITHUB_TOKEN)
      --workers int            Number of parallel repository workers (default 5)
  -h, --help                   help for git-leak-check
```

### Examples

```bash
# Scan yourself (unauthenticated, 60 req/h limit)
git-leak-check your-github-username

# Authenticated — 5 000 req/h, handles large accounts
git-leak-check your-github-username --token ghp_xxxxxxxxxxxx

# Or use the environment variable
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
git-leak-check your-github-username

# Include forks, check 50 commits per repo
git-leak-check your-github-username --include-forks --commits-per-repo 50

# JSON output (pipe into jq, store in file, …)
git-leak-check your-github-username --json | jq '.records[] | select(.classification=="warning")'
```

---

## E-mail classification

| Class | Meaning |
|---|---|
| `safe` | `*@users.noreply.github.com` — nothing private exposed |
| `⚠ leaked` | Address from a known personal provider (see list below) |
| `info` | Other domain (corporate, custom, unknown) — review manually |

**Detected private providers:** gmail.com · gmx.de/net · web.de · yahoo.com · outlook.com · hotmail.com · icloud.com · me.com · t-online.de · posteo.de · protonmail.com · pm.me · tutanota.com · mailbox.org · fastmail.com · live.com · aol.com · yandex.com · freenet.de · and more.

---

## IP-address classification

Commit messages are scanned for IPv4 and IPv6 addresses. Each one is classified as:

| Class | Meaning |
|---|---|
| `⚠ public` | Globally routable address — may expose a server, home network, or VPN endpoint |
| `private` | RFC 1918 (`10.x`, `172.16–31.x`, `192.168.x`), loopback, link-local, or unspecified — low risk |

In `--json` mode these appear under the `ips` array, with `public_ips` / `private_ips` counts in `summary`.

---

## How to fix a leak

### 1 — Stop leaking going forward

Find your GitHub noreply address at **github.com/settings/emails**, then:

```bash
git config --global user.email "12345678+youruser@users.noreply.github.com"
```

Enable **"Block command line pushes that expose my email"** on the same settings page.

### 2 — Rewrite existing history

```bash
pip install git-filter-repo

git filter-repo --email-callback \
  'return b"12345678+youruser@users.noreply.github.com"'

git push --force-with-lease
```

> **Warning:** rewriting history changes commit SHAs. Coordinate with collaborators and re-clone all local copies afterwards.

---

## Development

```bash
make test     # run unit tests with race detector + coverage
make build    # compile to ./bin/git-leak-check
make lint     # golangci-lint (requires separate install)
make tidy     # go mod tidy
```

### Project layout

```
git-leak-check/
├── cmd/
│   └── root.go          # Cobra CLI — flags, orchestration
├── internal/
│   ├── github/
│   │   ├── client.go    # API client, worker-pool, rate-limit handling
│   │   └── types.go     # GitHub response types + EmailRecord
│   ├── classify/
│   │   ├── classifier.go    # Email classification logic
│   │   ├── ip.go            # IP extraction + public/private classification
│   │   └── classify_test.go # Table-driven unit tests
│   └── output/
│       ├── pretty.go    # Coloured terminal output
│       └── json.go      # JSON output
├── main.go
├── Makefile
└── README.md
```

---

## License

MIT — see [LICENSE](LICENSE).
