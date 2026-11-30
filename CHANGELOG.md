# Changelog

## Unreleased

- Henad (renamed from Nous; Nous Research holds the NOUS trademark), optional offline AI insights. `cloudripper henad savings`, `spikes` and `ask` explain cost spikes, suggest savings, and answer questions about the inventory using the Ollama model on this computer only (loopback addresses only, no proxies, no redirects). Nothing leaves the machine. It is off by default. Turning it on shows a warning and requires typing `I understand`: a modal with a text field in the desktop app (Confirm stays disabled until it matches), and a typed prompt in the CLI. `--i-understand` is the non-interactive form; the global `--yes` does not turn it on. `cloudripper henad disable` and the desktop switch turn it off. `cloudripper nous`, `CLOUDRIPPER_NOUS_*` and an existing `nous.json` still work. See docs/HENAD.md.

- CloudRipper Pro, stage 1, lives in `pro/` as its own Cloudflare Worker (`cloudripper-pro`). It is not deployed. It has email magic-link sign-in, multiple cloud accounts per user, report upload and history with D1 and R2, API tokens, a minimal dashboard, Stripe Checkout and Customer Portal with monthly and optional annual prices, and weekly email summaries through Cloudflare Email Sending.
- `cloudripper upload` sends a scan report to a Pro server with an API token. It scans locally, or sends a saved `--output json` report with `--file`. `--every` repeats the scan and upload on this machine. Cloud credentials stay local.
- The marketing site download walkthrough points at the pinned v0.3.0 CLI archives and desktop packages.
- The marketing site and README put the windowed desktop app ahead of the CLI walkthrough, and spell out that the CLI archives contain a README plus the `cloudripper` program, not the desktop app. The next CLI release will also include `INSTALL.txt`.

## [0.3.0] - 2026-11-21

- A read-only desktop app lives in `desktop/` and is built with Wails v3.1.0. It opens on the embedded fictional sample, shows local AWS, GCP, Azure, and Cloudflare credential status without displaying secrets, and shows rip, cost, optimizer recommendations, and find-bills. It exports HTML, CSV, and JSON and can raise watch alerts through Slack, email, and an operating-system notification. It does not apply changes, scale, run schedules, or start chaos experiments.
- macOS desktop artifacts from pushes to `main` and from version tags are signed with a Developer ID Application certificate and notarized. Pull request artifacts stay ad-hoc signed. Windows installers stay unsigned, and SmartScreen still warns. Linux packages stay unsigned.
- The marketing site includes a CLI download walkthrough for Windows, macOS, and Linux.
- The module requires Go 1.26.10. Wails v3 requires Go 1.26 or newer, and 1.26.10 includes the `crypto/x509` security fix. CLI release archives stay `CGO_ENABLED=0`.
- Scan, cost, provider setup, demo loading, and find-bills orchestration used by the CLI now live in `internal/runtime`, which the desktop app calls. CLI commands and output are unchanged.

## [0.2.0] - 2026-11-10

- `cloudripper demo` prints rip, cost, and optimize-style output from a fictional multi-cloud sample embedded in the binary. It does not use credentials or the network. Amounts are made up and are not real spend or real savings.
- `find-bills --sample` reads that same embedded card export as `docs/examples/sample-card-export.csv`, with no file and no network.
- `--output html` writes one self-contained report for commands that print rows, including `rip`, `cost`, `optimize`, and `find-bills`. Values are escaped. Unpriced costs are `n/a`. Missing actuals are `unavailable`, not `$0`.
- Table color is on only when stdout is a terminal. `--no-color` and a non-empty `NO_COLOR` turn it off. `json`, `csv`, and `html` are never colored.
- README lists the read-only cloud calls this code makes, and how many API requests each command sends. AWS Cost Explorer is cited at $0.01 per request for the primary billing view, from AWS's pricing page.

### Fixed

- Cloudflare Pages listing requests `per_page=10` and walks every page. The live `GET /accounts/{account_id}/pages/projects` API returns HTTP 400 for `per_page` 15, 20, 25, and 50.
- `cost --output json` uses the same snake_case resource schema as `rip --output json`. Unpriced rows, including Cloudflare inventory, have `cost_usd: null` instead of `0`. Priced rows from other providers stay numeric, including a real zero estimate.
- JSON monetary totals (`estimated_total`, `actual_total`, snapshot `total_usd`, and snapshot service and resource amounts) are rounded to the nearest cent.
- Cost summaries say `across 1 service` and `across N services`.
