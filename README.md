# Go OSINT Scraper

A command-line tool written in Go for gathering Open Source Intelligence (OSINT) on domains and usernames. Useful for reconnaissance in cybersecurity, penetration testing, and privacy research.

## Features

All domain checks run concurrently, so a full scan takes about as long as the slowest single check:

- **DNS Lookup** – Resolves A/AAAA records for a domain
- **DNS Sweep** – Resolves MX/NS/TXT/CNAME records and parses SPF/DMARC policy from TXT
- **TLS Certificate Inspector** – Reads the site's certificate: issuer, expiry, and every hostname in its Subject Alternative Names
- **WHOIS Lookup** – Retrieves domain registration info (requires `whois` installed)
- **Reverse DNS Lookup** – Resolves the domain's IP(s) and performs a real PTR lookup on each
- **IP Geolocation** – Country/city/ISP for each resolved IP (via the free ip-api.com)
- **Subdomain Enumeration** – Checks a list of common subdomains and reports which actually resolve
- **Certificate Transparency Search** – Queries crt.sh for every subdomain that has ever appeared on a public TLS certificate for the domain
- **Page Harvester** – Extracts emails, phone numbers, crypto wallet addresses, and social media links from the homepage
- **Technology Fingerprinting** – Shows HTTP headers for basic tech insight
- **Security Headers Grade** – Grades the site A–F on recommended security headers (HSTS, CSP, etc.), similar to securityheaders.com
- **Wayback Machine History** – First/last archive.org snapshot for the domain
- **Port Scan** *(opt-in via `--ports`)* – Concurrent TCP connect scan of ~15 common ports
- **Username Check** – Checks whether a profile exists on GitHub, GitLab, Keybase, Hacker News, Telegram and Reddit; X is listed as unverifiable with a link to check by hand
- **Username Variations** *(opt-in via `--variations`)* – Also checks common variations of the username (`user1`, `real_user`, etc.) against the platforms reliable enough to trust for this
- **Export Results** – Saves the full scan output to a report file
- **JSON Output** *(via `--json`)*: Prints the results as JSON instead, for piping into `jq`, scripts or other tools

<img width="1437" height="744" alt="image" src="https://github.com/user-attachments/assets/b85a7edc-4737-4e23-ab7f-5a84cb6f1b82" />
<img width="1433" height="771" alt="image" src="https://github.com/user-attachments/assets/4bd0a6cd-fd44-4bbb-bd34-c5ea240a3602" />
<img width="1436" height="771" alt="image" src="https://github.com/user-attachments/assets/44a4fc14-854d-4814-8252-78752787c3e3" />
<img width="1440" height="306" alt="image" src="https://github.com/user-attachments/assets/157c48e7-1e0f-41ad-acb3-711ae6192251" />


## Installation

Ensure you have Go installed (`go version`), then:

```bash
git clone https://github.com/r-morato/Go-OSINT-Scraper.git
cd Go-OSINT-Scraper
go mod tidy
```

## Usage

```bash
go run . --domain example.com --user octocat
```

Include a port scan (only scan hosts you're authorized to scan):

```bash
go run . --domain example.com --ports
```

Also check common variations of a username:

```bash
go run . --user johndoe --variations
```

Get JSON for another tool instead of the coloured summary:

```bash
go run . --domain example.com --json | jq '.domain.ct_subdomains'
go run . --user johndoe --json | jq -r '.username.platforms[] | select(.found) | .url'
```

With `--json`, stdout carries only the JSON (no banner or colours), and the text report is written only if you also pass `--output`. Checks that couldn't run show up as an `..._error` field (e.g. `"tls_error"`) rather than disappearing, and sections or fields with nothing in them are left out.

### Options

- `--domain`, `-d` — Domain to scan (e.g., `example.com`)
- `--user`, `-u` — Username to check across platforms (e.g., `octocat`)
- `--output`, `-o` — File to write the full report to (default: `osint_report.txt`)
- `--ports`, `-p` — Also scan common TCP ports on `--domain`
- `--variations`, `-v` — Also check common variations of `--user` (e.g. `user1`, `real_user`, `the_user`)
- `--json`, `-j`: Print results as JSON on stdout instead of the coloured summary

<img width="629" height="484" alt="image" src="https://github.com/user-attachments/assets/9a94efc9-f59d-4131-a277-3f2a030c4d6d" />


## Output

Results are printed to the console (with color-coded status) and exported in full to the report file.

> A few caveats worth knowing:
> - **X** serves the same client-rendered page for real and nonexistent profiles unless you're logged in, so the tool doesn't guess: X is reported as **unverifiable** with the profile link to open yourself (`"unverifiable": true` in `--json`), and it's left out of `--variations`.
> - **Reddit** is checked through its public JSON API (`/user/<name>/about.json`) rather than the profile page, which looks the same either way. A missing account and a suspended one both come back as not found.
> - **A blocked or rate-limited check** (HTTP 403, 429, 5xx) is reported as "could not determine (HTTP …)" rather than "not found": only a 404 counts as a profile not existing.
> - **Hacker News** occasionally reports "could not determine" instead of found/not found — it serves a generic block page under heavy request bursts, and the tool would rather say "unsure" than guess wrong.
> - **Phone numbers** are extracted with a regex over page text — treat matches as leads, not verified numbers.
> - **crt.sh, Keybase, and the Wayback Machine** are free, rate-limited third-party services and occasionally time out or are unreachable; the tool reports this gracefully rather than failing the whole scan.

## Dependencies

- [`github.com/spf13/cobra`](https://github.com/spf13/cobra) — CLI framework
- [`github.com/fatih/color`](https://github.com/fatih/color) — Colored terminal output
- `whois` command must be installed on your system (Linux/macOS: `brew install whois` or `apt install whois`)
