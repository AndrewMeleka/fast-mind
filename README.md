# fast-mind

A small terminal chat client for [Ollama](https://ollama.com), wrapped in a
[Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI with live
markdown rendering, Tab-to-cycle models, per-turn autosave, and an
AI-generated transcript filename you can pop straight into `nvim`.

Designed to drop into a `tmux` popup (`prefix + C-g` in the bundled
`.tmux.conf`) for a quick "ask the model something" loop without leaving the
editor.

```
┌─ fast-mind @ https://ollama.andrewnageh.com ───────────────────────────┐
│ gpt-oss:20b — Tab cycles · Esc opens in nvim · blank line exits        │
│                                                                        │
│ 🙋 human                                                                │
│ how do I idle a goroutine until a channel closes?                      │
│                                                                        │
│ 🤖 computer                                                             │
│   Range over the channel — the loop exits when the channel is closed:  │
│   ┌────────────────────────────────────────────────────────────────┐    │
│   │ for v := range ch {                                            │    │
│   │     handle(v)                                                  │    │
│   │ }                                                              │    │
│   └────────────────────────────────────────────────────────────────┘    │
│                                                                        │
│ 🙋 human: ▏                                                             │
└────────────────────────────────────────────────────────────────────────┘
```

## Features

- **Streaming chat** against any Ollama-compatible `/api/chat` endpoint.
- **Tab cycles models** from your configured list; the selection is
  persisted to `default_model` so the next launch starts where you left off.
- **Live markdown rendering** via Glamour — code blocks, lists, bold/italic,
  and headings (with the `## `/`### ` source prefixes stripped so headings
  read as headings, not as raw markdown).
- **Autosave every turn** to the conversation directory you point `-c` at.
- **AI-generated filename** — the first model in the resolved list writes a
  3–5 word slug from your opening question, so files look like
  `2026-06-18-142301-how-do-i-fix-the-leak.md`.
- **`Esc` opens the transcript in `nvim`** from inside the popup; close
  nvim and you're back in the chat.

## Install

### Quick install (prebuilt binary)

Downloads the latest release for your OS/arch and drops the `fastmind` binary
into `/usr/local/bin` (or `~/.local/bin`). No clone, no toolchain:

```sh
curl -fsSL https://raw.githubusercontent.com/AndrewMeleka/fastmind/main/install.sh | sh
```

Overrides:

```sh
# pin a version
curl -fsSL https://raw.githubusercontent.com/AndrewMeleka/fastmind/main/install.sh | FASTMIND_VERSION=v0.1.0 sh
# choose the install dir
curl -fsSL https://raw.githubusercontent.com/AndrewMeleka/fastmind/main/install.sh | FASTMIND_INSTALL_DIR="$HOME/bin" sh
```

Linux and macOS (amd64 / arm64) ship prebuilt binaries. Other platforms should
build from source (below).

### With Go

```sh
go install github.com/andrewnageh/fast-mind/cmd/fastmind@latest
```

`go install` drops the binary at `$(go env GOPATH)/bin/fastmind` — add that
directory to `$PATH` if it isn't already.

### From source

```sh
git clone https://github.com/AndrewMeleka/fastmind && cd fastmind
go mod tidy
go install ./cmd/fastmind
```

### Prerequisites (runtime)

- `nvim` on `$PATH` (for the `Esc → open transcript` hotkey)
- Network access to your Ollama host

## Run

```sh
fastmind                            # save transcripts to ./fastmind/ (created if missing)
fastmind -c ~/notes/chats           # save transcripts somewhere else
fastmind --conversation-dir ./ai    # long form of -c
fastmind resume                     # pick a saved transcript and keep chatting
fastmind resume -c ~/notes/chats    # resume from a non-default dir
```

In tmux, `prefix + C-g` opens an 80% × 80% popup. The binding passes
`-d "#{E:HOME}"` so the popup launches in `$HOME` — combined with the
default `-c ./fastmind`, that means every chat triggered from tmux lands
under **`~/fastmind/`** regardless of which pane you were in.

### Flags

| Flag                            | Default       | Purpose                                                                                                                                            |
| ------------------------------- | ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `-c`, `--conversation-dir DIR`  | `./fastmind`  | Directory where markdown transcripts are written. Created if missing; resolved to an absolute path internally so the on-screen "saved →" line is unambiguous. |

### Keys

| Key                       | Action                                                       |
| ------------------------- | ------------------------------------------------------------ |
| `Enter`                   | Submit the current prompt                                    |
| `Enter` on empty line     | Quit                                                         |
| `Tab`                     | Cycle to the next configured model and persist `default_model` |
| `Ctrl-R`                  | Open the resume picker for saved transcripts in the current `-c` dir |
| `Esc`                     | Open the saved transcript in `nvim` (or quit if empty)       |
| `↑` / `↓` / PgUp / PgDn   | Scroll the chat viewport                                     |
| `Ctrl-C`                  | Force quit                                                   |

In the resume picker: `↑`/`↓` (or `k`/`j`) move, `Enter` resumes, `Esc`
cancels back to the current chat.

## Configuration

All settings (except the conversation directory, which is a flag) live in
**`~/.config/fastmind/fastmind.conf`**. The file is auto-created with a
commented template the first time you run `fastmind`.

Format: simple `key=value` lines. `#` starts a comment. Whitespace around
keys, the `=`, and values is trimmed.

```ini
# fastmind config
# Auto-created on first launch; Tab inside the TUI rewrites default_model.

ollama_host=https://ollama.andrewnageh.com

# Pinned models for Tab cycle. Leave empty to auto-discover via /api/tags.
# Example: models=gpt-oss:20b,llama3.1:8b,gemma4:31b
models=

# Model the TUI starts on. Updated when you press Tab.
default_model=

# Glamour style: dark, light, dracula, ascii, notty.
# Leave empty for the bundled style (dark with hashtag-prefix stripped).
style=
```

### Keys

| Key             | Type                 | Default                          | Purpose                                                                                                                                                            |
| --------------- | -------------------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ollama_host`   | string               | `https://ollama.andrewnageh.com` | Base URL of the Ollama instance. `/api/chat` and `/api/tags` are appended.                                                                                         |
| `models`        | comma-separated list | *(empty → auto-discover)*        | Pinned model order for Tab cycling. When empty, fastmind queries `/api/tags` at startup and uses the installed models in the order Ollama returns them.            |
| `default_model` | string               | *(empty → `models[0]`)*          | Model the TUI starts on. **Tab rewrites this line every press**, so the last selection is restored on the next launch. Ignored if not present in the resolved list. |
| `style`         | string               | *(empty → bundled custom)*       | Glamour style name: `dark`, `light`, `dracula`, `ascii`, `notty`. The bundled default is a dark style with the literal `## `/`### ` heading prefixes stripped.     |

### Tab persistence

Pressing Tab cycles to the next entry of the resolved list, prints
`model → <new>` in the status line, and rewrites the `default_model=` line
of `fastmind.conf` in place — comments and unrelated keys are preserved. If
the write fails, the failure is appended to the status line.

### Title generator

The **first entry** of the resolved list — whether from `models=` or
`/api/tags` — is also the model used to summarise your opening question
into the filename slug. If you care about title quality, put a strong
general-purpose model first in `models=`.

## Saved transcripts

Each conversation is written as a single markdown file under the directory
passed to `-c` (or the current working directory by default):

```
# what does idiomatic go look like

## 🙋 human

what does idiomatic go look like?

## 🤖 computer

…response…
```

The file is rewritten after every turn — if you nuke the popup mid-stream,
nothing is lost. The filename starts as `YYYY-MM-DD-HHMMSS.md` and is
renamed to `YYYY-MM-DD-HHMMSS-<slug>.md` once the title generator returns.

## Resuming a saved conversation

Either launch with `fastmind resume`, or hit `Ctrl-R` inside the TUI. The
picker lists `*.md` files in the current `-c` dir, newest first. `Enter`
parses the file back into message history and points autosave at the same
file — new turns append in place rather than starting a new transcript.
`Esc` cancels back to whatever you were doing before.

## Project layout

```
fast-mind/
├── cmd/
│   └── fastmind/          # binary entrypoint
├── internal/
│   ├── cli/               # Cobra root command + -c flag
│   ├── config/            # fastmind.conf load / persist
│   ├── ollama/            # streaming /api/chat + /api/tags client
│   ├── conversation/      # message history + markdown save
│   ├── title/             # AI-generated title slug
│   └── tui/               # Bubble Tea model / update / view / style
└── go.mod
```

## Troubleshooting

- **`fastmind: command not found`** — the binary lives at
  `$(go env GOPATH)/bin/fastmind`. Add `$HOME/go/bin` to `$PATH`.
- **`list models from … failed`** — `ollama_host` is unreachable. Test with
  `curl "$(grep ollama_host ~/.config/fastmind/fastmind.conf | cut -d= -f2)/api/tags"`,
  or pin a `models=` line so fastmind skips the lookup.
- **Headings look flat** — switch styles with `style=dracula` (or another
  built-in) in the config. If colours look approximated, enable truecolor
  in tmux with `set -ga terminal-overrides ",*:Tc"`.
- **`Esc` doesn't open nvim** — make sure `nvim` is on `$PATH`. The popup
  delegates to whatever the shell would find.
