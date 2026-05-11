# PHP Switcher — Product Requirements Document

**Status:** Draft v0.3
**Owner:** Ardani
**Last updated:** 2026-05-11
**Changes since v0.2:**
- Performance budgets reframed as measured targets, with a `phps bench` validation hook.
- Specified ambiguous-resolution UX (silent pick + warning to stderr).
- Docker listed-only behavior now visible in `list` mock; `phps use docker-*` rejection spec.
- New §6.9 Failure modes (no active version, missing binary, `remove` semantics).
- New §6.10 Global CLI flag conventions.
- Linux probe table added to §6.1.
- Clarified `restart_fpm` is Brew-scoped; Herd manages its own fpm lifecycle.
- New §3.1 Principles — "phps never edits your shell config silently."

---

## 1. Summary

`phps` (PHP Switcher) is a cross-source terminal tool that discovers every PHP installation on a developer machine — regardless of where it came from (Herd, Homebrew, manual build, Docker, asdf, phpenv, system) — and lets the user switch the active version with a single command, without manually editing `PATH` in `.zshrc` / `.bashrc`.

---

## 2. Problem

A typical macOS PHP developer ends up with PHP installed from many sources at the same time:

- Laravel Herd
- Homebrew (`php@8.1`, `php@8.2`, `php@8.3`, …)
- Manually compiled builds in `/usr/local`, `/opt`, or home directories
- Docker containers / images
- Version managers (`asdf`, `phpenv`)
- macOS system PHP

The pain points:

1. **No source of truth.** `which php` only tells you what won the `PATH` race.
2. **PATH conflicts.** Injecting another PHP into `.zshrc` rarely works because earlier entries shadow it.
3. **No safe switching.** Switching today means hand-editing shell config, restarting the shell, and praying.
4. **Tool fragmentation.** Each source (Herd UI, `brew link`, `asdf global`) only knows about its own installations.

---

## 3. Goals & Non-goals

**Goals**
- Detect **all** PHP installations across known sources.
- Show, at a glance, which PHP is active and **where it came from**.
- Switch the active PHP globally or per-project with one command.
- Eliminate manual `PATH` juggling by routing through a single managed shim.
- Diagnose and fix existing `PATH` conflicts.

**Non-goals**
- Installing new PHP versions (delegated to Herd/Brew/asdf/etc.).
- Managing PHP extensions, Composer, or php-fpm internals.
- A GUI.
- Windows support in v1 (macOS + Linux first).

### 3.1 Principles

1. **Never silently edit shell config.** Every modification to `.zshrc` / `.bashrc` / `.profile` is shown as a unified diff and explicitly confirmed.
2. **Coexist, don't replace.** asdf / phpenv / Herd keep working as their users expect. `phps` is the unifier on top.
3. **Single shim, single source of truth.** `~/.phps/shims/` is the only PHP-related entry in `PATH`. Switching changes a file, not `PATH`.
4. **No telemetry.** Pure local tool.
5. **Scriptable by default.** Every command supports `--json` and meaningful exit codes.

---

## 4. Users & user stories

Primary user: backend / full-stack PHP developer on macOS who works on multiple projects pinned to different PHP versions.

- As a dev, I want `phps list` to show every PHP on my machine with **version + source + path**.
- As a dev, I want `phps use 8.3` to switch globally, instantly, without restarting my shell.
- As a dev, I want `phps current` to tell me which PHP is active **and which source it came from**.
- As a dev, I want `phps local 8.2` inside a project to pin that project to a version.
- As a dev, I want `phps doctor` to scan my `PATH` and tell me exactly which entries are causing conflicts and how to fix them.
- As a dev, I want to register a manually built PHP via `phps add /opt/php-custom/bin/php`.

---

## 5. Decisions

| Question | Decision | Rationale |
|---|---|---|
| Tool name | `phps` | Short and fast to type; `.phps` is a file extension, not a CLI binary — no real clash. |
| Coexistence with asdf / phpenv | List their installs as sources; do not wrap or replace them. | Users keep their version-manager workflows; `phps` becomes the unifier. |
| php-fpm restart on switch | Off by default; opt-in via `--restart-fpm` and `[switch] restart_fpm = true`. Brew services only. | Surprise service restarts are worse than an explicit flag. Herd manages its own fpm. |
| Docker as a switch target | v1: **listed only** with a `(no-switch)` marker. `phps use docker-*` rejects with an explanation. Phase 3 enables real switching. | Routing every `php` call through `docker run` has subtle TTY / cwd / volume issues. |
| Telemetry | None. | Trust friction without a product win. |
| Distribution | Homebrew tap + GitHub Releases binaries + `curl \| sh` installer. | Covers the realistic install paths. |

---

## 6. Feature spec

### 6.1 Detection

Probes run at scan time. Each detected binary is verified with `php -r 'echo PHP_VERSION;'`.

**macOS probes**

| Source | Probe |
|---|---|
| Laravel Herd | `~/Library/Application Support/Herd/bin/php*` |
| Homebrew (Apple Silicon) | `/opt/homebrew/opt/php*/bin/php` |
| Homebrew (Intel) | `/usr/local/opt/php*/bin/php` |
| asdf | `~/.asdf/installs/php/*/bin/php` |
| phpenv | `~/.phpenv/versions/*/bin/php` |
| MAMP | `/Applications/MAMP/bin/php/php*/bin/php` |
| System | `/usr/bin/php` |
| Manual | User-registered paths in config |
| Docker (listed only) | `docker images` filtered to PHP images |

**Linux probes** (Phase 2)

| Source | Probe |
|---|---|
| apt (Debian/Ubuntu) | `/usr/bin/php`, `/usr/bin/php8.*`, `/usr/lib/php/*/bin/php` |
| dnf (Fedora/RHEL) | `/usr/bin/php`, `/opt/remi/php*/root/usr/bin/php` |
| Snap | `/snap/php/current/bin/php` |
| Linuxbrew | `/home/linuxbrew/.linuxbrew/opt/php*/bin/php` |
| asdf | `~/.asdf/installs/php/*/bin/php` |
| phpenv | `~/.phpenv/versions/*/bin/php` |
| Manual prefix | `/usr/local/php*/bin/php`, `/opt/php*/bin/php` |
| System | `/usr/bin/php` |
| Manual | User-registered paths in config |

**Source precedence** (when `phps use 8.3` is ambiguous):

1. Manually registered
2. Herd
3. Homebrew
4. asdf
5. phpenv
6. MAMP / Linuxbrew
7. System

**Ambiguous-resolution UX.** When the resolver has multiple matches, it picks by precedence and emits a one-line warning to **stderr**:

```
warning: '8.3' matched multiple installations; using herd-8.3.6.
         pin precisely with `phps use brew-php@8.3` or `phps use asdf-8.3.4`.
```

stdout still gets a clean confirmation so the command stays pipe-friendly. No interactive prompt — keeps every command scriptable.

### 6.2 Commands

| Command | Purpose |
|---|---|
| `phps init` | Interactive first-run: scan, pick default, print shell-init line, offer to clean up `.zshrc`. |
| `phps list` | Show all detected PHPs (version, source, path, active marker). `--json` for scripts. |
| `phps current` / `phps which` | Print active PHP, source, and resolved binary. |
| `phps use <version\|alias>` | Switch global active version. |
| `phps local <version>` | Write `.php-version` in cwd. |
| `phps add <path> [--name <alias>]` | Register a manual PHP binary. |
| `phps remove <name>` | **Unregister only.** Never deletes files. For manual entries: removes from config. For detected sources: hides from `list` (added to `[ignore]`). |
| `phps doctor` | Inspect `PATH`, find conflicts, suggest fixes. |
| `phps refresh` | Force re-scan, ignoring cache. |
| `phps bench` | Measure shim overhead and switch latency on the current machine. |
| `phps shell-init [zsh\|bash\|fish]` | Print shell integration snippet. |
| `phps completions <shell>` | Generate shell completions. |

### 6.3 Version-resolution algorithm

When the shim runs, the active version is resolved in this order (first match wins):

1. `$PHPS_VERSION` env var (escape hatch for CI and one-off invocations).
2. Walk up from cwd looking for `.php-version`, stopping at filesystem root or `$HOME` (whichever comes first). `.php-version` directly in `$HOME` is intentionally ignored to avoid cross-project leaks.
3. `~/.phps/version` (global default).
4. No match: failure mode in §6.9.

A version-file value may be any of:

| Value | Meaning |
|---|---|
| `herd-8.3.6` | Exact alias — pin precisely. |
| `8.3.6` | Exact version — pick by source precedence if multiple matches. |
| `8.3` | Major.minor — highest patch matching, by source precedence. |
| `8` | Major — highest 8.x matching, by source precedence. |
| `prod` | User-defined alias from config. |

### 6.4 Companion binaries (shim scope)

The shim covers binaries that **must travel with a specific PHP build**:

- `php`
- `php-config`
- `phpize`
- `phpdbg`
- `pear`
- `pecl`

All are symlinked from `~/.phps/shims/` to a single shim binary that resolves the active version and `exec`s the right underlying tool.

**Not shimmed:** Composer, Laravel installer, project-local tools. They live globally and call `php`, which already goes through the shim.

### 6.5 Switching mechanism

A single shim directory at `~/.phps/shims/` is the only PHP entry the user needs in `PATH`. One line in `.zshrc`:

```sh
eval "$(phps shell-init zsh)"
```

This prepends `~/.phps/shims` and unsets stale `PHP_*` envs.

At runtime, the shim:

1. Resolves the active version (§6.3).
2. Looks up the registered binary for that version.
3. `exec`s it with the original argv.

Switching only rewrites the version file — `PATH` order never has to change.

### 6.6 First-run UX (`phps init`)

1. Scans the machine for PHP installations.
2. Prints a summary table.
3. Prompts (arrow-key picker): "Which one should be the default?"
4. Writes `~/.phps/version`.
5. Prints the exact `eval "$(phps shell-init zsh)"` line to paste into `.zshrc`.
6. Offers to scan `.zshrc` / `.bashrc` / `.profile` for stale `PATH=...php...` lines and remove them — shown as a unified diff, confirmed before writing (see §3.1).

### 6.7 Doctor algorithm

Each check is a `(probe, finding, fix)` triple:

| Probe | Finding | Suggested fix |
|---|---|---|
| `which -a php` | Multiple `php` entries in `PATH`, shim not first | "Move `~/.phps/shims` to the front of `PATH` in `~/.zshrc` line N" (exact diff shown). |
| Grep `~/.zshrc`, `~/.bashrc`, `~/.profile` for `php` | Stale `export PATH=...php...` lines | Show the line; suggest deletion with a unified diff. |
| `brew list --formula \| grep ^php` | Brew `php` linked while shim is active | "Run `brew unlink php`; the shim handles resolution." |
| Compare `~/.phps/cache.json` mtime vs source binary mtimes | Cache stale | "Run `phps refresh`." |
| Walk for `.php-version` in cwd ancestry | References an unknown version | "No registered PHP matches `8.5`. Did you mean `8.3`?" |
| `php -v` via shim vs direct call to resolved binary | Mismatch | Broken shim; show resolved binary, reported version, likely cause. |
| Read `PATH` order | Both Herd and Brew PHP directories present in `PATH` outside the shim | "These bypass the shim. Remove or rely on the shim." |
| Stat the active resolved binary | Missing on disk | "Active version `herd-8.3.6` is gone (Herd auto-update?). Run `phps refresh` or `phps use <other>`." |

Exit code: `0` if clean, `1` if any findings. `--json` for editor integrations.

### 6.8 Configuration & precedence

Precedence, highest wins:

1. CLI flag (e.g. `--source herd`)
2. Env var (`PHPS_VERSION`, `PHPS_CONFIG`)
3. Project `.php-version`
4. Global `~/.phps/version`
5. Config file (`~/.config/phps/config.toml`)
6. Built-in defaults

Sample config:

```toml
[general]
auto_refresh = false
cache_ttl_seconds = 3600

[switch]
restart_fpm = false              # opt-in: restart php-fpm via `brew services` on `phps use`.
                                 # Brew-managed fpm only — Herd manages its own fpm lifecycle.

[[sources.manual]]
name = "custom-8.4-debug"
path = "/opt/php-custom/bin/php"

[aliases]
prod = "8.2"                     # `phps use prod` -> 8.2

[ignore]
paths = ["/usr/bin/php"]         # hide noisy system PHP from `list`
```

### 6.9 Failure modes

| Scenario | Behavior | Exit code |
|---|---|---|
| No active version (no `$PHPS_VERSION`, no `.php-version`, no `~/.phps/version`) | Shim prints to stderr: `phps: no PHP version configured. Run 'phps init' or 'phps use <version>'.` | 78 (config error) |
| Active version resolves to a missing binary (e.g. Herd auto-updated, Brew uninstalled) | Shim prints to stderr: `phps: active PHP 'herd-8.3.6' resolves to a missing binary (<path>). Run 'phps refresh' or 'phps use <other>'.` | 127 (command not found) |
| `phps use 8.9` (no match) | Print available versions to stderr; suggest closest match. | 1 |
| `phps use docker-php@8.3` in v1 | Reject: `phps: Docker sources are listed only in v1; switching is planned for v3. Use a Herd or Brew install for now.` | 2 (misuse) |
| `phps remove <name>` for a detected (non-manual) source | Adds path to `[ignore]`; prints note that re-installing the source won't bring it back without removing the ignore entry. | 0 |
| `phps remove <name>` for a manual source | Removes from config. Never touches files on disk. | 0 |
| `phps remove herd-*` | Reject: "Herd entries can't be removed because Herd manages them. Use `[ignore]` to hide instead, or uninstall via Herd." | 2 |
| Lock file contention | Wait up to 2s, then fail with `phps: another phps process is mutating state; try again.` | 75 (tempfail) |

### 6.10 Global CLI flag conventions

Applied uniformly across commands:

| Flag | Behavior |
|---|---|
| `--json` | Machine-readable output. Schema is stable from Phase 3 onward. |
| `--quiet`, `-q` | Suppress non-error output on stdout. Warnings still go to stderr. |
| `--no-color` | Disable ANSI colors. Also respects the `NO_COLOR` env var. |
| `--config <path>` | Override config file location (otherwise `~/.config/phps/config.toml`). |
| `--verbose`, `-v` | Debug logging to stderr. Repeatable: `-vv` for trace. |
| `--help`, `-h` | Per-command help. |
| `--version` | `phps` binary version. |

stdout = result. stderr = warnings, diagnostics, prompts. Exit codes follow §6.9.

---

## 7. UX mockups

### `phps list`

```
  ALIAS              VERSION   SOURCE     PATH
* herd-8.3.6         8.3.6     Herd       ~/Library/Application Support/Herd/bin/php83
  brew-php@8.3       8.3.4     Homebrew   /opt/homebrew/opt/php@8.3/bin/php
  brew-php@8.2       8.2.18    Homebrew   /opt/homebrew/opt/php@8.2/bin/php
  asdf-8.1.27        8.1.27    asdf       ~/.asdf/installs/php/8.1.27/bin/php
  custom-8.4-debug   8.4.0RC1  Manual     /opt/php-custom/bin/php
  docker-php@8.3     8.3.4     Docker     image: php:8.3-fpm                (no-switch)
  system             8.1.0     System     /usr/bin/php

* = active
(no-switch) = listed only in v1; real switching is planned for Phase 3.
```

### `phps current`

```
Active:   herd-8.3.6 (8.3.6)
Source:   Herd
Resolved: /Users/ardani/Library/Application Support/Herd/bin/php83
Set by:   ~/.phps/version (global)
```

### `phps use 8.3` (ambiguous)

stdout:
```
Switched: herd-8.3.6 (8.3.6)
Previous: brew-php@8.2 (8.2.18)
```
stderr:
```
warning: '8.3' matched multiple installations; using herd-8.3.6.
         pin precisely with `phps use brew-php@8.3` or set an alias in config.
```

### Shim with no version set

```
$ php -v
phps: no PHP version configured.
      Run 'phps init' for an interactive setup, or 'phps use <version>'.
$ echo $?
78
```

### `phps doctor` (with findings)

```
phps doctor — 3 findings

✗ Multiple PHP binaries in PATH (shim is not first)
  Found:
    /opt/homebrew/bin/php
    /Users/ardani/.phps/shims/php
  Fix: move ~/.phps/shims to the front of PATH.
       Edit ~/.zshrc line 42:
         - export PATH="/opt/homebrew/bin:$PATH"
         + export PATH="$HOME/.phps/shims:/opt/homebrew/bin:$PATH"

✗ Stale PATH export in ~/.zshrc
  Line 58: export PATH="/usr/local/opt/php@7.4/bin:$PATH"
  This PHP is not installed. Remove the line.

⚠ Cache older than Herd binaries
  Run: phps refresh
```

---

## 8. Technical approach

- **Language:** Go. Single static binary, fast startup (critical — the shim runs on every `php` call), easy Homebrew distribution.
- **Distribution:** Homebrew tap (`brew install ardani/tap/phps`), GitHub Releases binaries, `curl \| sh` installer.
- **Output:** human-readable + color by default; `--json` and `--quiet` for scripting (§6.10).
- **Cache:** detection results in `~/.phps/cache.json`, TTL-bound; invalidated on `phps refresh` or mtime mismatch.
- **Concurrency:** read-only ops are lock-free; mutating ops (`use`, `add`, `remove`) take a file lock on `~/.phps/.lock` (§6.9).

**Performance budgets** — these are **targets, validated by `phps bench`** in CI on a reference machine (initial reference: MacBook Pro M2, macOS 14, warm disk cache). The first MVP run records baselines; budgets below are revisited after v0.1 ships if reality disagrees.

| Operation | Target | Measured how |
|---|---|---|
| Shim overhead per `php` invocation | < 15ms | `phps bench shim` — runs `php --version` 1000× via shim, subtracts direct-binary baseline. |
| `phps use <version>` wall-clock | < 100ms | `phps bench switch` — measures end-to-end including version-file write. |
| `phps list` cold | < 500ms | `phps bench list --cold` — clears cache first. |
| `phps list` warm | < 50ms | `phps bench list` — cached path. |

Implementation choices that protect the budgets: no cgo, lazy config load, plain-text version file (no JSON parse on shim hot path), single-binary symlinked for all companion shims (no exec chain).

---

## 9. Testing strategy

- **Unit:** detection probes use a virtual filesystem abstraction so each source (Herd, Brew Apple-Silicon, Brew Intel, asdf, phpenv, MAMP, system, Linux variants) is fixtured.
- **Integration:** a Docker matrix simulates polluted dev machines (Herd + Brew + asdf simultaneously). CI runs `phps init` non-interactively and asserts detected count + chosen default + `doctor` is clean afterward.
- **Failure-mode tests:** every row in §6.9 has a regression test asserting exit code + stderr message.
- **Shim benchmarks:** `phps bench` runs on every PR; +5ms regression against baseline blocks merge.
- **Real-machine smoke test:** maintainer Mac with Herd + Brew + asdf is the manual gold standard before releases.

---

## 10. Success metrics

| Metric | Target | Measurement |
|---|---|---|
| Detection coverage on a polluted dev machine | ≥ 95% of installed PHPs found | Manual checklist against the maintainer's reference machine, plus the Docker-matrix integration tests. |
| Global switch latency | < 100ms | `phps bench switch` in CI. |
| Shim overhead | < 15ms | `phps bench shim` in CI. |
| Doctor effectiveness | 0 follow-up PATH-conflict reports from users who ran `doctor` and applied suggestions | Tracked via GitHub Issues label `path-conflict` post-launch. |

---

## 11. Phased roadmap

**Phase 1 — MVP**
- Detection: Herd, Homebrew, manual paths, system
- Commands: `init`, `list`, `current`, `use`, `add`, `remove`, `shell-init`, `bench`
- Shim with global version file
- Failure modes (§6.9) wired
- macOS only

**Phase 2 — Project pinning & diagnostics**
- `.php-version` resolution (§6.3)
- `phps local`, `phps doctor`
- asdf + phpenv detection
- Linux support (probe table in §6.1)
- Shell completions (zsh / bash / fish)

**Phase 3 — Ecosystem**
- Docker as a real switch target (not just listed)
- `--restart-fpm` for `brew services` (Herd's fpm out of scope)
- MAMP detection
- Stable `--json` schema for editor integrations

---

## 12. Risks

- **Shim overhead** on every `php` call — must stay tight; Go startup is fine but any heavy init would kill it. `phps bench` is the early-warning system.
- **Herd & Homebrew auto-updates** can rename or relocate binaries; mtime-based cache invalidation + missing-binary failure mode (§6.9) are the mitigations.
- **User shell config drift** — old `PATH` exports may linger. `phps doctor` is the mitigation; the Principle in §3.1 keeps `phps` from making it worse.
- **Per-project resolution edge cases** — monorepos, symlinked roots, CI environments. The `$HOME` walk boundary in §6.3 is the main mitigation.
- **Name collision** — `phps` is unused on Homebrew core but worth re-checking just before launch.
