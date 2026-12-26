@AGENTS.md

## graphify

Code graph: run `uv tool install graphifyy` once per machine, then `graphify update .` after cloning.

## CI gofmt (do this before you finish)

Push to `main` and every pull request run `.github/workflows/ci.yml`. The `test` job step `gofmt` fails when `gofmt -l .` prints any file. That is the usual red CI after a Go edit: struct fields and `const` blocks lose alignment (`cmd/kino/serve.go`, `internal/tgsource/service.go` are the pattern).

Before you end a task that touches `.go` files:

1. Format the files you changed: `gofmt -w <files>`.
2. `gofmt -l <files>` must print nothing.
3. Do not stop while those files would fail the `gofmt` step.

On Windows, `gofmt -l .` can list extra files because of CRLF. Format only the files you edited. Check `git diff` is alignment, not a repo-wide rewrite.
