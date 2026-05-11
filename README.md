# phps — PHP version switcher

One tool to discover every PHP on your Mac and switch between them. No PATH juggling.

## Why

A typical PHP dev ends up with PHP installed from many places — Laravel Herd, Homebrew, manual builds, Docker. `which php` only tells you which one won the PATH race, and editing `.zshrc` to swap versions is brittle because earlier entries in PATH shadow later ones.

`phps` puts a **single shim** at the front of your PATH and switches versions by rewriting **one file**. Your PATH order never has to change.

## Install

### Homebrew (recommended)

```sh
brew install aa-ardanirahman/phps/phps
```

### From source

```sh
./install.sh
```

This builds the Go binary, installs it to `/opt/homebrew/bin/phps` (Apple Silicon) or `/usr/local/bin/phps`, and runs the interactive setup.

After install, add this line to your `~/.zshrc` (or `~/.bashrc`):

```sh
eval "$(phps shell-init zsh)"
```

Reload your shell:

```sh
exec zsh
```

Verify:

```sh
phps doctor
```

### Custom install prefix

```sh
./install.sh --prefix ~/.local       # binary goes to ~/.local/bin/phps
./install.sh --no-init               # skip the interactive setup
```

## Usage

```sh
phps list                  # show all detected PHPs
phps current               # show active PHP, source, and resolved binary
phps use 8.3               # switch globally (by version)
phps use brew-php@8.2      # switch to a specific alias
phps use herd-8.1.34       # switch to an exact alias
phps local 8.2             # write .php-version in the current directory
phps add /opt/php-custom/bin/php --name custom-debug
phps remove custom-debug   # unregister a manual entry (never deletes files)
phps refresh               # re-scan installations
phps doctor                # diagnose PATH conflicts
phps bench                 # measure shim overhead
phps shell-init zsh        # print the shell-init line
```

### Version queries

| Query | Matches |
|---|---|
| `8` | any 8.x.x (highest patch, by source precedence) |
| `8.3` | any 8.3.x |
| `8.3.6` | exactly 8.3.6 |
| `herd-8.3.6` | the exact alias |
| custom alias from config | whatever you map |

When a query is ambiguous (e.g. `8.3` matches both Herd 8.3.30 and Brew php@8.3), phps picks by **source precedence** (Manual → Herd → Homebrew → System) and prints a warning to stderr telling you the exact alias to pin if you want a different one.

## How it works

`~/.phps/shims/` contains symlinks for `php`, `php-config`, `phpize`, `phpdbg`, `pear`, `pecl` — all pointing at the `phps` binary. The shell-init line prepends this directory to `PATH`.

When you run `php`, the shim:

1. Reads your active version from `$PHPS_VERSION`, then the nearest `.php-version` walking up from cwd (stops at `$HOME`), then `~/.phps/version` (global default).
2. Looks up the matching binary in its detection cache.
3. `exec`s the real PHP with your argv.

Switching versions only rewrites `~/.phps/version`. Your PATH never changes.

## Project pinning

```sh
cd my-project
phps local 8.2          # writes .php-version
```

From now on, running `php` inside `my-project/` (or any subdirectory) uses PHP 8.2 — regardless of the global default. Commit `.php-version` so the rest of the team gets the same behavior.

## Configuration

Config lives at `~/.config/phps/config.json`. Most fields are managed by `phps add` / `phps remove`. Sample:

```json
{
  "general": { "cache_ttl_seconds": 3600 },
  "switch": { "restart_fpm": false },
  "manual": [
    { "name": "custom-8.4-debug", "path": "/opt/php-custom/bin/php" }
  ],
  "aliases": {
    "prod": "8.2"
  },
  "ignore": [
    "/usr/bin/php"
  ]
}
```

Resolution precedence (highest wins):

1. CLI flag
2. Env var (`PHPS_VERSION`)
3. Project `.php-version`
4. Global `~/.phps/version`
5. Config file
6. Built-in defaults

## Status

Phase 1 MVP. Detects:

- Laravel Herd
- Homebrew (Apple Silicon and Intel paths)
- System (`/usr/bin/php`)
- Manually registered binaries (via `phps add`)

**Skipped intentionally:** Herd's `~/.../Herd/bin/php` wrapper script (it's itself a version-selector — we use the versioned `php83`, `php84`, etc. instead). Brew's `/opt/homebrew/opt/php/bin/php` symlink is deduplicated against the versioned formula it points at.

### Coming next (Phase 2+)

- asdf / phpenv detection
- Linux probes (apt, dnf, snap, Linuxbrew)
- `phps doctor` improvements (parse `.zshrc` for stale PATH exports)
- `phps init` offers to clean up stale shell config (with confirmation diff)
- Shell completions (zsh / bash / fish)
- Docker as a real switch target (currently listed only)
- `--restart-fpm` for Brew services

## Failure modes

| Scenario | Exit code | Message |
|---|---|---|
| No active version configured | 78 | "no PHP version configured. Run 'phps init'..." |
| Active version's binary is missing on disk | 127 | "active PHP '...' resolves to a missing binary..." |
| `phps use 8.9` (no match) | 1 | "no installation matches..." |
| `phps use docker-*` in v1 | 2 | Docker switching is planned for v3 |
| `phps remove herd-*` | 2 | Herd entries are managed by Herd |
| `phps use <unknown alias>` | 1 | Unknown alias |

## Global flags

| Flag | Behavior |
|---|---|
| `--json` | Machine-readable output |
| `--quiet`, `-q` | Suppress non-error output |
| `--no-color` | Disable ANSI colors (also respects `NO_COLOR`) |
| `--help`, `-h` | Per-command help |
| `--version` | Show the `phps` binary version |

## Requirements

- Go 1.22+ to build from source
- macOS (Linux support is Phase 2)

## Layout

```
phps/
├── main.go                    # entrypoint; dispatches CLI vs shim by argv[0]
├── install.sh                 # build + install script
├── PRD.md                     # full product spec
└── internal/phps/
    ├── cli.go                 # command dispatcher + global flags
    ├── shim.go                # hot path: resolve active version, exec real binary
    ├── detect.go              # source probes
    ├── match.go               # version query → installation
    ├── resolve.go             # .php-version walk
    ├── store.go               # ~/.phps state, atomic writes
    ├── config.go              # ~/.config/phps/config.json
    ├── output.go              # color/JSON/quiet output
    ├── types.go, errors.go    # shared
    └── cmd_*.go               # one file per subcommand
```

See `PRD.md` for the full spec, decisions, and roadmap.

## License

MIT — see [LICENSE](LICENSE).
