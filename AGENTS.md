# Rules for coding agents

## Work on the dev copy, never on the installed Kino

Two copies of Kino run on the maintainer's computer. The installed one is in daily use.

| | Installed Kino: hands off | Kino Dev: use this one |
|---|---|---|
| Service | `%LOCALAPPDATA%\kino\kino.exe` | `.dev\kino-dev.exe` in this repository |
| Port | 8099 | 8100 |
| Version | the latest GitHub release | the code in this folder |
| App | `%LOCALAPPDATA%\Programs\kino-desktop`, coral icon | `pnpm dev`, green icon |
| Telegram | the main account | another account |

Do not, unless the user asks for exactly that in this conversation:

- copy, build or install anything into `%LOCALAPPDATA%\kino` or `%LOCALAPPDATA%\Programs\kino-desktop`
- change its `.env`, `data` or `library`
- stop or restart it. That includes `Stop-Process -Name kino`, the scheduled task `kino`, and whatever listens on 8099
- run `install.ps1`, `install-windows.cmd` or `install-nightly-windows.cmd`. They replace the installed copy
- run `kino.exe` or `go run ./cmd/kino` in the root of this repository. The `.env` there can hold the bots and the channel of the installed copy
- copy bot tokens, the channel or a Telegram session from the installed copy to the dev copy

To try a change:

- `pnpm run restart` builds the dev service and starts it again
- `pnpm dev` does the same and opens the app
- `pnpm dev:stop` stops the dev service
- `pnpm desktop:mock` opens the app against made-up data, with no service and no Telegram

The log is `.dev\data\kino.log`. A git worktree has its own `.dev`, and only one dev service can use port 8100 at a time.

The installed copy gets a change through a GitHub release, never from a local build.

## Finding code

If `graphify-out/graph.json` exists, ask the graph before you grep or read many files:
`graphify query "<question>"`, `graphify explain "<name>"`, `graphify path "<a>" "<b>"`.
After changing code, run `graphify update .`.
