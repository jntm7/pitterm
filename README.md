# PitTerm

<img src="https://github.com/user-attachments/assets/9539b978-bb9e-4d51-8802-cf8c76446878"/>

![License](https://img.shields.io/github/license/jntm7/pitterm)
![Release](https://img.shields.io/github/v/release/jntm7/pitterm?color=E10600)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Homebrew](https://img.shields.io/badge/Homebrew-jntm7%2Ftap-FBB040?logo=homebrew&logoColor=white)

Access and view historical F1 data from the terminal. Browse seasons, races and sessions, then read results, weather, pit stops, standings and team line-ups from 2023 onward. It reads public data from OpenF1 and Jolpica, so it needs no account or API key.

## Install

Homebrew (macOS, Linux):

```bash
brew install jntm7/tap/pitterm
```

Go:

```bash
go install github.com/jntm7/pitterm@latest
```

Install script (macOS and Linux, or Windows PowerShell):

```bash
curl -fsSL https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.sh | bash
```

```powershell
irm https://raw.githubusercontent.com/jntm7/pitterm/main/scripts/install.ps1 | iex
```

Or download an archive for your platform from [Releases](https://github.com/jntm7/pitterm/releases) and put `pitterm` on your `PATH`.

## CLI Usage

```bash
pitterm                  # Open the TUI
pitterm --version        # Print the version (or -v)
pitterm --help           # Show usage (or -h)
```

## TUI Usage

Browse in columns: **Seasons › Races › Sessions**. Press `Enter` on a session to open it, then switch between its views with `Tab`: Info, Results, Weather, Pit Stops, Driver Standings, Constructor Standings and Teams.

Press `Tab` on the first screen to browse a season's teams and drivers instead.

| Key | Action |
|---|---|
| `↑` `↓` / `k` `j` | Move, or scroll a session view |
| `→` / `l` | Next column |
| `←` / `h` / `Esc` | Back |
| `Enter` | Open a session |
| `←` `→` / `h` `l`, `Tab`, `1`-`7` | Switch session views |
| `Tab` | Switch between races and teams |
| `r` | Retry a failed load |
| `q` | Quit |

## Terminal Support

Recommended terminals:

- **macOS/Linux**: Rex, Ghostty, kitty, iTerm2
- **Windows**: Windows Terminal (PowerShell or pwsh)

## Data Sources

### Historical Session Data

- [OpenF1 API](https://openf1.org/)

### Driver Profile Info

- [Jolpica F1 API](https://github.com/jolpica/jolpica-f1/)

## License

[MIT](LICENSE)
