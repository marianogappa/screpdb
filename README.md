# screpdb

screpdb is an advanced Starcraft replay reporting tool. A quiet companion to your SC:R sessions.

## 👉 [Install screpdb and see what it does at **marianogappa.github.io/screpdb**](https://marianogappa.github.io/screpdb/?utm_source=github&utm_medium=readme)

[English](README.md) | [한국어](README.ko.md)

[![Release](https://img.shields.io/github/v/release/marianogappa/screpdb)](https://github.com/marianogappa/screpdb/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/marianogappa/screpdb)](go.mod)
[![Coverage](https://img.shields.io/badge/coverage-82%25-brightgreen)](scripts/coverage.sh)
[![Replay load throughput](https://img.shields.io/badge/replay%20load-28.1%20replays%2Fsec-brightgreen)](.github/workflows/bench-load.yml)

<!-- load-bench-start -->
<sub>35.54 ms/replay · corpus: 166 replays · GitHub-hosted 2-core runner · updated automatically on merge to main</sub>
<!-- load-bench-end -->

## Features
### Filtering and finding replays by high-level semantic features
<img width="1680" alt="Game list: filter and find replays by high-level semantic features" src="docs/images/game-list.png" />

### Game summary: each player's build order, noteworthy events, skill tier and unit composition, with progamers recognised
<img width="1680" alt="Game summary: per-player build order, semantic events, skill tier, spellcasts and unit composition" src="docs/images/game-summary.png" />

### Curated game events, each drawn on the map
<img width="1680" alt="Curated game events with map overlays" src="docs/images/game-events.png" />

### Hotkey intel: what each player keeps on which key, all game long
<img width="1520" alt="Per-key hotkey timeline for both players" src="docs/images/game-hotkeys.png" />

### …and the hotkeyed buildings drawn on the map where they were built
<img width="293" alt="Map overlay of hotkeyed buildings, labelled with their hotkey" src="docs/images/game-hotkeys-map.png" />

### Build order detection, de-duped and charted against usual progamer timings
<img width="1680" alt="Build order detection with charts and progamer timing bands" src="docs/images/build-orders.png" />

### Built-in progamer profiles alongside the players in your own library
<img width="1680" alt="Players list with built-in progamer profiles" src="docs/images/players-list.png" />

### Skill: where every player in your library sits from beginner to pro, metric by metric, with progamers for reference
<img width="1680" alt="Skill: beginner to pro estimate and per-metric placement, with progamers for reference" src="docs/images/skill.png" />

### Per-player hotkey signature, including the built-in progamers
<img width="1680" alt="Per-player hotkey signature" src="docs/images/player-hotkey-signature.png" />

### Alliance timeline and team stacking detection on multiplayer melee games
<img width="1680" alt="Alliance timeline and team stacking detection" src="docs/images/alliances.png" />

## Installation

**Windows**

[Download screpdb](https://github.com/marianogappa/screpdb/releases/latest/download/screpdb-gui-windows-amd64.exe) and open it. If Windows says it protected your PC, click **More info → Run anyway**. screpdb moves itself out of Downloads, adds Start Menu and Desktop shortcuts, and opens in your browser.

<details>
<summary>Trouble opening it?</summary>

The app is not code-signed, so:

- **Defender or other antivirus** may quarantine it (a known false positive for unsigned Go binaries). Restore it from Protection History.
- **Work PCs** with AppLocker or WDAC may block it outright.

</details>

<details>
<summary><strong>Linux</strong></summary>

```bash
curl -fsSL https://raw.githubusercontent.com/marianogappa/screpdb/main/install.sh | sh
```

Or with Homebrew / Linuxbrew:

```bash
brew install marianogappa/screpdb/screpdb   # upgrade later: brew update && brew upgrade screpdb
```

Then run `screpdb`. Upgrade by re-running the installer or with the in-app **Update** button.

<details>
<summary>Read the installer first, or install manually</summary>

[`install.sh`](install.sh) is short and dependency-free: it downloads the binary for your OS/arch, checks it against the release's signed `SHA256SUMS`, and copies it to `~/.local/bin`. To audit before running:

```bash
curl -fsSL https://raw.githubusercontent.com/marianogappa/screpdb/main/install.sh -o screpdb-install.sh
less screpdb-install.sh
sh screpdb-install.sh
```

Or download the binary from the [Releases page](https://github.com/marianogappa/screpdb/releases) yourself:

```bash
chmod +x screpdb-linux-amd64                              # or screpdb-linux-arm64
mkdir -p ~/.local/bin && mv screpdb-linux-amd64 ~/.local/bin/screpdb
```

</details>

</details>

<details>
<summary><strong>macOS</strong></summary>

```bash
brew install marianogappa/screpdb/screpdb   # upgrade later: brew update && brew upgrade screpdb
```

Or, without Homebrew:

```bash
curl -fsSL https://raw.githubusercontent.com/marianogappa/screpdb/main/install.sh | sh
```

Then run `screpdb`. Neither method triggers the Gatekeeper "unidentified developer" block.

<details>
<summary>Prefer a direct download? (this one <em>does</em> hit Gatekeeper)</summary>

Download the binary for your Mac from the [Releases page](https://github.com/marianogappa/screpdb/releases), then:

```bash
chmod +x screpdb-darwin-arm64                          # or screpdb-darwin-amd64
xattr -d com.apple.quarantine screpdb-darwin-arm64     # clear the browser-download quarantine
mkdir -p ~/.local/bin && mv screpdb-darwin-arm64 ~/.local/bin/screpdb
```

Keep it in a writable folder (not `~/Downloads` or a Homebrew prefix) so the in-app Update button works.

</details>

</details>

<details>
<summary><strong>Windows: Scoop or the CLI</strong></summary>

<details>
<summary>Prefer Scoop? (also installs the <code>screpdb</code> CLI)</summary>

```powershell
scoop install git   # required by 'scoop bucket add' (skip if you already have git)
scoop bucket add screpdb https://github.com/marianogappa/screpdb
scoop install screpdb
```

Run **`screpdb-gui`** for the app or `screpdb` for the CLI. Upgrade with `scoop update screpdb`. Seeing an old version? Run `scoop update` (no package name) first to refresh the bucket.

No Scoop yet? Install it first:

```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
irm get.scoop.sh | iex
```

</details>

<details>
<summary>Want the CLI without Scoop?</summary>

Grab **`screpdb-windows-amd64.exe`** from the [Releases page](https://github.com/marianogappa/screpdb/releases). The same SmartScreen and antivirus notes apply. You can also [build from source](#building-from-source).

</details>

</details>

🛡️ **Secured:** on Windows, screpdb runs sandboxed at Low integrity, so even a compromised replay parser can only write to screpdb's own data folder. On macOS and Linux there is no OS sandbox yet; writes are confined in-process to the app-data and replays folders. See [Security / I/O model](#security--io-model).

See [CHANGELOG.md](CHANGELOG.md) for release notes.

### Building from source

You'll need Go 1.25.2 or later. Use `make build` (not a bare `go build`) so the embedded dashboard UI assets are rebuilt first:

```bash
git clone https://github.com/marianogappa/screpdb.git
cd screpdb
make build
```

## Uninstall

**1. Remove the binary**

| Installed with | Command |
| --- | --- |
| Windows download or PowerShell installer | `Remove-Item -Recurse -ErrorAction SilentlyContinue "$env:LOCALAPPDATA\Programs\screpdb", "$([Environment]::GetFolderPath('Programs'))\screpdb.lnk", "$([Environment]::GetFolderPath('Desktop'))\screpdb.lnk"` |
| Scoop (Windows) | `scoop uninstall screpdb` |
| Homebrew (macOS/Linux) | `brew uninstall screpdb` |
| One-line installer / manual | Delete the binary you placed (e.g. `~/.local/bin/screpdb`) |

**2. Delete the data folder** (optional — skip this to keep your data for a future reinstall).

```bash
# Windows (PowerShell)
Remove-Item -Recurse -Force "$env:LOCALAPPDATA\screpdb"

# macOS
rm -rf "$HOME/Library/Application Support/screpdb"

# Linux
rm -rf "${XDG_CONFIG_HOME:-$HOME/.config}/screpdb"
```

## Developer features

<details>
<summary>MCP server and full OpenAPI — click to expand</summary>

- Server / API: `./screpdb dashboard` (also the default when run with no subcommand) starts the HTTP server and opens the dashboard UI. All UI functionality is exposed as a JSON API — [OpenAPI schema available](api/openapi/dashboard.v1.yaml). Run it headless as an API-only server (no UI, no browser) with `--headless`:

```bash
./screpdb dashboard --headless -p 8000
# then: curl http://localhost:8000/api/health
```

- MCP server: point an MCP client (Claude Desktop, Claude Code, Cursor, …) at your replays and ask questions in natural language about any game, player, matchup, build order, or event. A curated read-only subset of the API is reachable; nothing that changes local state is.

```bash
./screpdb mcp
```

If you want to build something on top of screpdb's API or MCP, let me know. I'm open to facilitating this, but I won't add untested features otherwise.

</details>

## Specification — how the numbers are computed

<details>
<summary>Every golden value — unit stats, build times, expert timings, detection thresholds — is generated from source and test-backed (see <code>SPECIFICATION.md</code>)</summary>

screpdb makes a lot of derived claims: "this is a **9 Pool**", "your Spawning
Pool was 6s late", "a Zealot takes 25.2s". Skeptical? Audit them.

[**SPECIFICATION.md**](SPECIFICATION.md) documents every golden value the app
relies on — unit names, build times, expert timings, costs, tech-tree rules,
detection thresholds, and more. It's:

- **Generated** from the Go source of truth (`go generate ./...`), so it can't drift from the code.
- **Test-backed** — CI fails if any value is wrong or the file is stale.

In short: not aspirational docs that rot, but a provably-accurate description of
what the app actually does.

</details>

<details>
<summary><strong>Verifying downloads</strong> — checksums + minisign signature</summary>

Each release publishes a `SHA256SUMS` file and a `SHA256SUMS.minisig` minisign signature alongside the binaries.

**Verify the checksum** (Linux/macOS):

```bash
sha256sum -c SHA256SUMS --ignore-missing
```

**Verify the checksum** (Windows PowerShell):

```powershell
Get-FileHash screpdb-windows-amd64.exe -Algorithm SHA256
# Compare the printed hash against the line in SHA256SUMS
```

**Verify the signature** (requires [minisign](https://jedisct1.github.io/minisign/)):

```bash
minisign -Vm SHA256SUMS -P 'RWS9gPPOydPD/tR8JBOelXKhif526NoAKY18dau7QHR4dqg84QMhJ5L/'
```

</details>

## Security / I/O model

screpdb minimizes its attack surface by routing all I/O through facades and keeping dependencies small (see [#135](https://github.com/marianogappa/screpdb/issues/135)). On **macOS and Linux** this is a best-effort, in-process guard; on **Windows** a Low-integrity worker adds a real OS write boundary.

<details>
<summary><strong>How the I/O model works</strong> — filesystem, Windows sandbox, network, self-update, enforcement</summary>

- **Filesystem** — all disk access goes through `internal/iofacade`, which permits reads/writes only within: a single per-OS **app-data directory** (`%LOCALAPPDATA%\screpdb` on Windows, `~/Library/Application Support/screpdb` on macOS, `$XDG_CONFIG_HOME/screpdb` on Linux) that holds settings, the Battle.net and game-asset caches, logs, crash reports, and extracted sample replays; and the configured replays folder (read replays, write "watch me" replays). A narrow, read-only exception walks up from the replays folder to find StarCraft's `CSettings.json`.
- **Windows OS sandbox** — on Windows the app splits into a Medium-integrity **launcher** and a **Low-integrity worker** ([#237](https://github.com/marianogappa/screpdb/issues/237)). The launcher marks the app-data directory Low-writable and relaunches the real worker at Low integrity; the worker keeps read-down access to replays anywhere but can only *write* into that one Low-labeled folder — every other write is refused by the OS, even from a compromised `screp`/`scmapanalyzer` parser. The launcher retains self-update (it must overwrite the install `.exe`) and brokers the single "watch me" write into the read-only replays folder on the worker's behalf. This does **not** stop a compromised parser from *reading* private files (Low integrity can read up-level); blocking reads needs AppContainer + a broker process, a deferred "Tier 2" follow-up.
- **Network** — the dashboard server binds to `localhost` only. The binary's outbound calls are confined to three sanctioned packages: **`internal/selfupdate`** ([#212](https://github.com/marianogappa/screpdb/issues/212)) queries GitHub Releases for self-update, verifying every byte against a minisign-signed `SHA256SUMS` (embedded public key) before any swap; **`internal/bnetfacade`** ([#317](https://github.com/marianogappa/screpdb/issues/317)) talks to SC:R's local web-api bridge (loopback only, path-prefixed to `/web-api/`) and downloads replays from `storage.googleapis.com` (allowlisted to the single path prefix `/starcraft-user-uploads-prod/S1-replays/`, with length + `seRS` magic-byte validation on every download); **`internal/netfacade`** houses localhost readiness probes.
- **Self-update** — updates are always user-initiated, never automatic. Package-manager installs (Scoop on Windows, Homebrew/Linuxbrew on macOS/Linux) and non-writable install directories are detected and excluded so the updater never fights `scoop update` / `brew upgrade` or needs elevation; those installs are pointed back at their package manager. The `curl | sh` and `install.ps1` installers drop into writable dirs (`~/.local/bin`, `%LOCALAPPDATA%\Programs\screpdb`), so in-app self-update keeps working there. On Windows, an app opened from the Downloads folder copies itself to `%LOCALAPPDATA%\Programs\screpdb`, writes Start Menu and Desktop shortcuts, relaunches from there and deletes the download. Self-written binaries carry no macOS quarantine xattr / Windows Mark-of-the-Web, so Gatekeeper/SmartScreen don't re-prompt after an update.
- **Enforcement** — `TestNoDirectIOOutsideFacades` (in `internal/iofacade`) parses the whole module on every `go test` run and fails the build if any package reaches the filesystem or network directly instead of through the facades. `internal/selfupdate`, `internal/bnetfacade`, and `internal/winsandbox` (the Windows process-spawn / integrity-labeling / broker surface) are the documented exceptions.

On **macOS and Linux** this is a best-effort, in-process guard, not an OS sandbox: paths handed to trusted dependencies (the screp parser, scmapanalyzer) are opened inside those libraries, and the facade only constrains screpdb's own code. On **Windows** the Low-integrity worker adds a real OS write boundary on top of the same facades.

</details>

### I/O Safety Audit

The LLM that authors each change records a dated, one-line verdict on whether it could weaken the I/O rules above (see `AGENTS.md`); `TestIOSafetyAuditPresent` fails CI if the log is empty, and the enforcement test above stays the authoritative guard.

<!-- IO-AUDIT:START -->
```
2026-11-28  OK. Concurrency hardening of the in-memory dashboard: only locks, panic guards and a cache bound, no new I/O surface. The replay-folder watcher's bookkeeping maps were written from both its own tickers and the rescan handler (an unrecoverable concurrent map write), so the walk is now serialised under a mutex and the change is applied after the lock drops. The library committer, loader workers and progress ticker, the load/watch goroutine, the watcher callback, the event hub fan-out and the websocket read pump now recover and report through crashreport. ReportPanic deduplicates per panic site and stops after 20 distinct reports per run, and report filenames gained a sequence suffix so same-second crashes no longer overwrite each other; the existing crash/ subdir and 10-file retention are unchanged. View.Memo no longer poisons a key after a panicking build, a snapshot keeps at most four filter views, and the read-once sample-set flag is atomic. CI gains a -race step over internal/crashreport and the concurrency and panic tests in internal/library and internal/dashboard. No new os/net calls, roots, hosts, endpoints, facade changes, enforcement-test change, or AlgorithmVersion bump.
```

<details>
<summary>Older I/O safety audit entries (click to expand, five most recent)</summary>

```
2026-11-28  OK. Removes the unused SignPath Windows signing steps from the release workflow and the code signing policy from the docs; CI and docs only, Windows binaries still ship unsigned with checksums and minisign as before, no runtime code, paths, network calls or allowlists change. The embedded ShieldBattery pro list is refreshed from the TL.net thread (RoyaL added, Rich's accounts no longer listed there); data only.
2026-11-27  OK. Insights become one trait card computed in Go from an embedded norms file (internal/dashboard/trait_norms.json) and the engine digests already cached, shown only for card types on an approved list; parsing also records how many army hotkey groups each player uses; the game Supply tab becomes Economy (supply, idle resources against income, workers) from the engine digest already in memory; the built-in pro Hotkeys tab shows each pro's late-game production style from an embedded data file (internal/propack/data/production_styles.json); the Hotkeys chart reads a time mark and a player from the URL; dev-only research tooling (scripts/corpus-warm, scripts/procorpus digests, scripts/production-styles, env-gated miner tests) never ships in the binary. No new app paths, network calls or allowlist changes.
2026-11-26  OK. Mech transition: a new engine game event, games list chip and player pill for a TvZ Terran who stops making bio and builds Factories, detected from the engine digests the library already holds; detector and UI only, no new paths, network calls, writes or allowlist changes.
2026-11-26  OK. The website gains a drafts folder (site/drafts) for articles merged ahead of their release, holding a first article on late-game production hotkeys; make pages leaves the folder out of the deployed site. Site and docs only, no app code, paths, network calls or allowlist changes.
2026-11-26  OK. Private feedback: internal/feedbackfacade is the only new network path. Only when the user presses Send in the feedback dialog, it makes one HTTPS POST of a JSON document (the typed message, an optional contact, the UI language, the app version, GOOS/GOARCH, at most four PNG or JPEG screenshots and at most three .rep replays the user picked in the browser, 9 MB in total, with replay names reduced to a safe base name) to https://screpdb-feedback.screpdb.workers.dev/ (exact URL, no redirects, 60 second timeout, 4 KB reply cap, no credentials or cookies); that Cloudflare Worker (feedback-worker/) relays it to a private Discord channel. The new POST /api/custom/feedback route only accepts application/json, so a cross-site form cannot trigger it. The footer, landing page and README also link to the author's Discord profile. No files are read or written and no allowlists change. The embedded ShieldBattery pro list is refreshed from the TL.net thread (Speed's account is now named SpeedTube); data only.
```

</details>

<!-- IO-AUDIT:END -->


## License, Contributing & Acknowledgements

- This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
- Due to security safeguards I can no longer accept PRs or other code contributions, but please feel free to file an [Issue](https://github.com/marianogappa/screpdb/issues) or add me on Discord as [jareth.the.goblin.king](https://discord.com/users/516408972652183576) for feedback and screenshots, and you're more than welcome to contribute non-code improvements.
- Built using the [github.com/icza/screp](https://github.com/icza/screp) library for StarCraft replay parsing. This project would have been impossible without [András Belicza](https://github.com/icza)'s work.
- Engine-powered features run on [openbw-go](https://github.com/marianogappa/openbw-go), a Go port of [OpenBW](https://github.com/OpenBW/openbw), the open-source StarCraft: Brood War engine. These features would have been impossible without Vegard Mella's work.
- Country flags on platforms that lack them (Windows) are drawn with the [Twemoji Country Flags](https://github.com/talkjs/country-flag-emoji-polyfill) font, whose artwork comes from [Twemoji](https://github.com/jdecked/twemoji) and is used under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
