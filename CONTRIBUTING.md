# Contributing to gopike

Thanks for taking a look. `gopike` is small on purpose, and most contributions fall into one of two buckets: adding an alias, or changing behaviour.

## Adding an alias

This is the most common contribution and the easiest to get merged.

Aliases live in `internal/registry/data/registry.json`. Add a key, keep the file alphabetical, and open a PR.

```json
{
  "chi": "github.com/go-chi/chi"
}
```

Rules:

- **No major-version suffix in the path.** Write `github.com/jackc/pgx`, not `github.com/jackc/pgx/v5`. gopike derives `/vN` from the version you request at runtime.
- **The alias should be the library's own short name.** `chi`, `zerolog`, `testify`. Not `router`, `log`, `db` - category names look convenient until a second library wants the same slot.
- **One library per PR**, unless you're adding a related set and say so in the description.
- **Popular enough that others will use it.** The embedded registry is a shared default, not a personal config. If it's specific to your stack, keep it in your own copy.

If two libraries have a reasonable claim to the same alias, the more widely used one wins and the other gets a qualified name. Say so in the PR if you hit this.

## Changing behaviour

Open an issue first if the change touches how aliases resolve, the JSON schema, or the CLI surface. These are cheap to discuss and expensive to undo - the registry file is something people edit locally, so schema changes break them silently.

Smaller fixes (bugs, error messages, tests, docs) don't need an issue. Just open a PR.

## Development

```bash
git clone https://github.com/dzenthai/gopike.git
cd gopike
go build -o gopike ./cmd/gopike
./gopike uuid
```

Before opening a PR:

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
```

`gofmt -l .` should print nothing. Standard library only - gopike has no dependencies, and a PR that adds one needs a reason in the description.

## Commit messages

Conventional-commit style, matching the existing history:

```
feat: add chi and zerolog aliases
fix: correct error message when go list fails
docs: document registry format
```

## Reporting bugs

Include the exact command you ran, what you expected, what happened, and the output of `go version` and `go env GOPATH`. If it's a resolution problem, the module path and version involved are the useful part.