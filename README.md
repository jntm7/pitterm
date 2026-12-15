# PitTerm

<!-- markdownlint-disable-next-line MD033 -->
<div align="center">

  ![License](https://img.shields.io/github/license/jntm7/pitterm)
  ![Release](https://img.shields.io/github/v/release/jntm7/pitterm?color=E10600)
  ![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
  ![Homebrew](https://img.shields.io/badge/Homebrew-jntm7%2Ftap-FBB040?logo=homebrew&logoColor=white)
  ![Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-FF75B5)

</div>

F1 history in your terminal. Browse seasons, races and sessions, then read results, weather, pit stops, standings and team line-ups from 2023 onward.

PitTerm is a single Go binary for macOS, Linux and Windows. It reads public data from OpenF1 and Jolpica, so it needs no account or API key.

## Install

### Homebrew

```bash
brew install jntm7/tap/pitterm
```

### Install script

macOS and Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.ps1 | iex
```

Both scripts install `pitterm` to `~/.local/bin` (`%USERPROFILE%\.local\bin` on Windows). The shell script accepts `--version <tag>` and `--install-dir <path>`, and reads `PITTERM_INSTALL_DIR`. The PowerShell script accepts `-Version` and `-InstallDir`.

### Releases

Download an archive from [Releases](https://github.com/jntm7/pitterm/releases) and put `pitterm` on your `PATH`.

| Platform | File |
|---|---|
| macOS (Apple Silicon) | `pitterm_darwin_arm64.tar.gz` |
| macOS (Intel) | `pitterm_darwin_amd64.tar.gz` |
| Linux (x64) | `pitterm_linux_amd64.tar.gz` |
| Linux (ARM64) | `pitterm_linux_arm64.tar.gz` |
| Windows (x64) | `pitterm_windows_amd64.zip` |
| Windows (ARM64) | `pitterm_windows_arm64.zip` |

Each release also lists `checksums.txt`.

### Go

```bash
go install github.com/jntm7/pitterm@latest
```

### Build from source

```bash
git clone https://github.com/jntm7/pitterm.git
cd pitterm
go build -o pitterm .
```

## CLI Usage

```bash
pitterm                  # Open the TUI
pitterm --version        # Print the version (or -v)
pitterm --help           # Show usage and environment variables (or -h)
```

Every setting in [Configuration](#configuration) can be overridden for one run with an environment variable:

```bash
PITTERM_REQUEST_TIMEOUT_SECONDS=20 PITTERM_CACHE_TTL_MINUTES=60 pitterm
```

## TUI Usage

PitTerm browses F1 history in columns, like the Finder's column view. Each column lists what is inside the row you highlight, so the next column is already filled in before you open it:

```
Seasons > Races > Sessions        Enter on a session opens the session screen
Seasons > Teams > Drivers > Driver details
```

Move down a list and the column to its right updates after a short pause. Press `→` or `Enter` to step into it, and `←` or `Esc` to step back. `→` stops at the Sessions column: only `Enter` opens a session. Column widths depend on the terminal width alone, so they never change as you move between columns. They keep a comfortable size and only shrink when the terminal is too narrow to show them all. The top bar always shows the full path.

Every arrow key has a vim twin: `h` is `←`, `j` is `↓`, `k` is `↑` and `l` is `→`.

| Key | Action |
|---|---|
| `↑` `↓` or `k` `j` | Move the highlight |
| `→` `l` | Go one column deeper (Seasons to Races to Sessions) |
| `Enter` | The same, and on a session, open the session screen |
| `←` `h` `Esc` `Backspace` | Go back one column |
| `Tab` | From Seasons, Races or Teams, switch between a season's races and its teams |
| `r` | Retry a failed load |
| `q` or `Ctrl+C` | Quit |

### Session screen

Press `Enter` on a session to open its screen (`→` and `l` do not open it). A tab strip runs across the top (`📋 1 Info  🏁 2 Results  ⛅ 3 Weather ...`) and the selected view fills the width below it, up to 120 columns. The seven views are Session Info, Race Results, Weather, Pit Stops, Driver Standings, Constructor Standings and Teams & Drivers. On a narrow terminal the tabs you are not on shrink to their icon and number, then to the icon alone.

| Key | Action |
|---|---|
| `←` `→` or `h` `l` | Previous or next view |
| `Tab` `Shift+Tab` | Cycle forward or back through the views |
| `1`-`7` | Jump to a view |
| `↑` `↓` or `k` `j` | Scroll the content |
| `Esc` `Backspace` | Back to the navigation screen, with the session still highlighted |

PitTerm needs a terminal of at least 60 columns by 20 rows.

## Configuration

Set these environment variables to change the defaults.

| Variable | Default | Description |
|---|---|---|
| `PITTERM_API_BASE_URL` | `https://api.openf1.org/v1` | OpenF1 API base URL |
| `PITTERM_DRIVER_PROFILE_API_BASE_URL` | `https://api.jolpi.ca` | Jolpica API base URL |
| `PITTERM_REQUEST_TIMEOUT_SECONDS` | `10` | HTTP request timeout in seconds |
| `PITTERM_CACHE_TTL_MINUTES` | `30` | How long cached responses stay valid, in minutes |

## Terminal Support

Recommended terminals:

- **macOS**: iTerm2, kitty, alacritty
- **Linux**: kitty, alacritty, GNOME Terminal
- **Windows**: Windows Terminal (PowerShell or pwsh)

## Data Sources

### Historical Session Data

- [OpenF1 API](https://openf1.org/)

### Driver Profile Info

- [Jolpica F1 API](https://github.com/jolpica/jolpica-f1/)

## License

MIT. See [LICENSE](LICENSE).
