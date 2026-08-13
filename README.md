# gopike

A tiny CLI that shortens `go get` by letting you refer to modules with short aliases.

```
gopike uuid          →  go get github.com/google/uuid
gopike pgx:v5.7.0    →  go get github.com/jackc/pgx/v5@v5.7.0
```

## What problem it solves

Go module paths are fully qualified URLs. That's a deliberate design choice — it gives Go a global namespace with no central registry and nothing to squat on — but it means adding a dependency involves typing (or looking up) something like `github.com/jackc/pgx/v5` correctly, major-version suffix included.

`gopike` keeps a JSON map of short aliases to module paths, resolves the alias, and hands the result to `go get`. The major-version suffix is derived from the version you ask for, so you don't have to remember whether a module is on `/v4` or `/v5`.

It is a thin wrapper, not a package manager. Everything it does ends in a normal `go get`, your `go.mod` and `go.sum` are updated by Go itself, and you can stop using it at any time with nothing to unwind.

## Usage

```
gopike <alias>
gopike <alias>:<version>
```

Examples:

| Command             | Runs                                    |
|---------------------|-----------------------------------------|
| `gopike uuid`       | `go get github.com/google/uuid`         |
| `gopike gin`        | `go get github.com/gin-gonic/gin`       |
| `gopike pgx:v5.7.0` | `go get github.com/jackc/pgx/v5@v5.7.0` |

Output from `go get` is streamed straight through, so downloads and errors look exactly as they normally would.

## Installation

You need Go installed. There are no prebuilt binaries yet — grab the source and build it.

### Linux / macOS

```bash
git clone https://github.com/dzenthai/gopike.git
cd gopike
go build -o ./bin/gopike ./cmd/gopike
```

Put the binary somewhere on your `PATH`:

```bash
# system-wide
sudo install -m 0755 ./bin/gopike /usr/local/bin/gopike

# or just for your user
mkdir -p ~/.local/bin
install -m 0755 ./bin/gopike ~/.local/bin/gopike
```

If you used `~/.local/bin`, make sure it's on your `PATH` — add `export PATH="$HOME/.local/bin:$PATH"` to `~/.bashrc` or `~/.zshrc` and open a new shell.

Check it worked:

```bash
which gopike
gopike uuid
```

### Windows (PowerShell)

```powershell
git clone https://github.com/dzenthai/gopike.git
cd gopike
go build -o ./bin/gopike.exe .\cmd\gopike
```

```powershell
$dir = "$env:USERPROFILE\bin"
New-Item -ItemType Directory -Force -Path $dir

Move-Item .\bin\gopike.exe $dir -Force

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
[Environment]::SetEnvironmentVariable('Path', "$userPath;$dir", 'User')
```

The `PATH` change applies to **new** terminals only. Open a fresh one, then:

```powershell
where.exe gopike
gopike uuid
```

### Shortcut

If `$(go env GOPATH)/bin` is already on your `PATH` — it usually is if you've installed Go tools before — one command does the whole job:

```bash
go build -o "$(go env GOPATH)/bin/gopike" ./cmd/gopike
```

```powershell
go build -o "$(go env GOPATH)\bin\gopike.exe" .\cmd\gopike
```

## Adding your own libraries

Aliases live in [`internal/registry/data/registry.json`](internal/registry/data/registry.json). It's a flat JSON object — alias on the left, module path on the right:

```json
{
  "pgx": "github.com/jackc/pgx",
  "gin": "github.com/gin-gonic/gin",
  "gorm": "gorm.io/gorm",
  "uuid": "github.com/google/uuid"
}
```

To add one, append a line and rebuild:

```json
{
  "chi": "github.com/go-chi/chi",
  "zerolog": "github.com/rs/zerolog"
}
```

```bash
go build -o "$(go env GOPATH)/bin/gopike" ./cmd/gopike
```

The rebuild is required: the registry is compiled into the binary with `go:embed`, so editing the file in an installed copy has no effect. Edit the source, rebuild, replace the binary.

### One rule about the module path

**Write the path without the major-version suffix.** `gopike` adds `/v2`, `/v5`, and so on based on the version you ask for.

```json
{
"bcrypt": "golang.org/x/crypto/bcrypt"
}
```

- `gopike pgx:v5.7.0` → tries `github.com/jackc/pgx/v5@v5.7.0`
- `gopike pgx:v4.18.0` → tries `github.com/jackc/pgx/v4@v4.18.0`

Before running `go get`, gopike checks whether the suffixed path actually exists (via `go list -m`) and falls back to the bare path if it doesn't — which covers modules that never adopted the `/vN` convention or that use `+incompatible`.

Aliases should be short and unambiguous to *you*. Names like `db` or `cache` are convenient right up until you want a second one; prefer the library's own name.

## Limitations

- Requires an explicit semantic version to resolve a major-version suffix. Bare aliases and non-semver versions (`latest`, branch names, commit SHAs) are passed to the unsuffixed path.
- Unknown aliases are rejected rather than passed through to `go get`.
- One alias per invocation.
- The registry is build-time only; there is no user-level config file yet.

## License

MIT — see [LICENSE](LICENSE).
