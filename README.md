# screentutor

screentutor sends a screenshot of a practice question to [Claude Code](https://docs.anthropic.com/en/docs/claude-code) when you press a shortcut. Claude's answer, with an explanation of each option, appears on a web page as it is written. Any phone or laptop on your home network can open that page.

It is a study aid: use it on practice quizzes, past papers and lecture slides to check your answers and see why the other options are wrong.

[![ci](https://github.com/ryczek02/screentutor/actions/workflows/ci.yml/badge.svg)](https://github.com/ryczek02/screentutor/actions/workflows/ci.yml)

## How it works

1. You press a shortcut. screentutor takes a screenshot of the whole screen or of one window.
2. It starts `claude -p` in headless mode and sends the PNG over stdin in Claude Code's `stream-json` format. Nothing is written to disk unless you pass `-save`.
3. The answer streams back token by token. screentutor forwards each piece to every open page over Server-Sent Events, so the page updates while Claude is still writing.

The page lists every screenshot of the session, newest first. Tap "Screenshot" under an answer to see the image it came from.

## Shortcuts

| Action | macOS | Windows and Linux |
|---|---|---|
| Capture the whole main screen | `Cmd+[` | `Ctrl+[` |
| Capture one window | `Cmd+]`, then click the window | `Ctrl+]` captures the focused window (Windows); click the window (Linux) |
| Quit | `Ctrl+C` in the terminal | `Ctrl+C` in the terminal |

While screentutor runs, browsers no longer receive `Cmd+[` and `Cmd+]` (back and forward on macOS). Press `Esc` during a window selection to cancel it.

## Requirements

- Claude Code installed and logged in. Run `claude` once in a terminal to log in; screentutor uses that session, so answers count against your Claude plan.
- macOS 12 or later, Windows 10 or later, or Linux with an X11 session.
- On Linux, one of `gnome-screenshot`, `spectacle`, `maim`, `scrot`, `grim` or ImageMagick's `import`.

## Install

Download the archive for your system from the [releases page](https://github.com/ryczek02/screentutor/releases), unpack it and run `screentutor` from a terminal.

On macOS the binary is not notarized. Remove the quarantine flag once:

```sh
xattr -d com.apple.quarantine ./screentutor
```

Or build it yourself with Go 1.26 or later:

```sh
git clone https://github.com/ryczek02/screentutor
cd screentutor
go build -o screentutor .      # Linux needs libx11-dev first
```

## Permissions

macOS asks for two permissions the first time. Grant them to the terminal app you start screentutor from (Terminal, iTerm, Ghostty and so on), then restart that terminal:

- System Settings > Privacy & Security > Accessibility, for the global shortcuts.
- System Settings > Privacy & Security > Screen & System Audio Recording, for the screenshots.

Windows asks for nothing. If the firewall prompt appears, allow access on private networks so your phone can reach the page.

## Usage

```sh
screentutor
```

The terminal prints two addresses and a QR code:

```
  On this computer: http://localhost:8765/?t=3f9c0a1b2c3d4e5f
  On your phone:    http://192.168.1.20:8765/?t=3f9c0a1b2c3d4e5f
```

Scan the QR code with the phone camera, or type the second address. The phone has to be on the same Wi-Fi network. The `t` value is a random token created at every start; without it the page returns 401. After the first visit a cookie keeps you signed in until screentutor restarts.

### Flags

| Flag | Default | Meaning |
|---|---|---|
| `-model` | Claude Code's default | Model passed to `claude --model`, for example `haiku` for faster answers or `opus` for harder questions |
| `-prompt` | explain the answer | Instruction sent with every screenshot |
| `-prompt-file` | | Read the instruction from a file |
| `-port` | `8765` | Port of the web page |
| `-save` | | Folder where each screenshot (`.png`) and answer (`.md`) is kept |
| `-image` | | Send one PNG at startup; handy for a test without shortcuts |
| `-no-hotkeys` | `false` | Run only the web page |
| `-no-token` | `false` | Serve the page without a token |
| `-open` | `true` | Open the page in the default browser |
| `-qr` | `true` | Print the QR code |
| `-claude` | `claude` | Path to the Claude Code CLI |

Example: keep a folder of everything you asked during a revision session.

```sh
screentutor -model sonnet -save ~/revision/networks
```

## Privacy

Screenshots go to Anthropic through Claude Code, under the same terms as the rest of your Claude Code use. Capture a window instead of the full screen when other windows show private data.

The page is served on all network interfaces of your computer. Anyone on the same network who has the address with the token can see your screenshots and answers. Do not use `-no-token` on shared or public networks.

## Development

```sh
go test ./...                                         # unit tests
SCREENTUTOR_LIVE=1 go test ./internal/capture/ -run Live   # takes one real screenshot
go run . -no-hotkeys -image question.png              # full round trip with Claude, no shortcuts
```

The tests do not call Claude. `internal/claude` starts the test binary itself as a fake `claude` that prints a recorded `stream-json` reply.

| Package | Contents |
|---|---|
| `internal/capture` | Screenshots: `screencapture` on macOS, Win32 on Windows, external tools on Linux |
| `internal/hotkeys` | Global shortcuts through [golang.design/x/hotkey](https://github.com/golang-design/hotkey) |
| `internal/claude` | Runs `claude -p` and parses its `stream-json` output |
| `internal/hub` | Keeps the screenshots of the session and broadcasts updates |
| `internal/web` | HTTP server, token check, SSE endpoint and the embedded page |
| `internal/netinfo` | Finds the LAN address to print |

GitHub Actions runs the tests on Linux, macOS and Windows for every push (`ci.yml`). Pushing a tag such as `v0.1.0` builds release archives for macOS (universal), Windows (amd64, arm64) and Linux (amd64, arm64) and attaches them to a GitHub release (`release.yml`).

## License

MIT
