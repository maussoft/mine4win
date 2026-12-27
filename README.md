# mine4win

Minesweeper for Windows, without ads, account or subscription. Written in Go
with [Windigo](https://github.com/rodrigocfd/windigo).

Minesweeper came with Windows up to Windows 7. The one in the Store that took
its place shows ads and sells a subscription to get rid of them. mine4win is
the game as it was: the same three levels, the same numbers in the same
colours, the flags, the clock and the face. It only looks like today. The grey
bevels and the red digits are gone, everything is flat and drawn from vectors,
and the field grows with the window. Nothing is sent anywhere.

![mine4win](screenshot1.png)

## Features

- Beginner (9 by 9, 10 mines), Intermediate (16 by 16, 40 mines), Expert (30
  by 16, 99 mines) and a custom field of up to 60 by 40.
- The first cell is never a mine, and neither are the cells around it, so a
  game always starts with an open area.
- A click on a number that has all its flags opens the cells around it. The
  middle button and both buttons at once do the same, as they always did.
- The tiles are drawn from SVG in the size of the window, so they are sharp in
  a small window and on a large screen. Choosing a level fits the window
  around the field, and so do Zoom In and Zoom Out (Options).
- A game that you leave is kept when you close the window, and goes on where
  it was, with its time.
- Statistics for each level: played, won, the row of games won and the best
  time.
- Question marks, which are off at first (Options, Question Marks).
- Tiles open from the click outwards. This can be turned off (Options,
  Animations).
- Can be played with the keyboard.
- Follows the light and dark app mode of Windows.
- Checks for a newer release on request (Help, Check for Updates) and installs
  it, or opens the download page in a portable copy. Nothing is checked
  automatically.

Where it differs from the old Minesweeper on purpose: the time is in minutes
and seconds and does not stop at 999, there is no window when a game ends (the
face and the time tell), there are no names with the best times and no sounds.
A custom game is not in the statistics.

## Mouse and keyboard

| Mouse                  | Action                                           |
| ---------------------- | ------------------------------------------------ |
| Left button            | Open a cell, or the cells around a number        |
| Right button           | Put a flag on a cell, or take it away            |
| Middle or both buttons | Open the cells around a number                   |
| Click on the face      | New Game                                         |

| Key              | Action                                                 |
| ---------------- | ------------------------------------------------------ |
| F2 or Ctrl+N     | New Game                                               |
| Ctrl+1 to Ctrl+3 | Beginner, Intermediate, Expert                         |
| Ctrl+4           | Custom                                                 |
| F4               | Statistics                                             |
| Ctrl+Plus        | Zoom In                                                |
| Ctrl+Minus       | Zoom Out                                               |
| Ctrl+0           | Restore Default Zoom                                   |
| Arrows           | Show the cursor, and move it                           |
| Space or Enter   | Open the cell, or the cells around a number            |
| F                | Put a flag on the cell, or take it away                |
| Enter            | New Game, when the game is over                        |
| Esc              | Let go of the cell that the mouse holds                |
| F1               | Help (this page)                                       |

## Install

Download `mine4win-<version>-amd64.msi` from the
[releases](https://github.com/maussoft/mine4win/releases) and run it. It
installs `mine4win.exe` in `%LOCALAPPDATA%\Programs\mine4win` and adds a
"mine4win" shortcut to the Start menu. It installs for the current user only,
so it does not need admin rights. Newer versions replace older ones. The
installer is signed by Maussoft B.V., see "Code signing" below.

After the install `mine4win` works in the Run box. A Minesweeper
from the Store stays where it is.

To use it without installing, download `mine4win-<version>-amd64.exe`
instead and run it from anywhere. It is the same program the installer
installs. For Windows on ARM there is `mine4win-<version>-arm64.exe`, a
native build that is only available as a portable exe; the installer works
there too, but runs the amd64 build emulated. The settings still go to
`%APPDATA%\mine4win`, and Check for Updates opens the download page instead
of installing.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash mine4win-<version>-amd64.exe

### Code signing

The installer and the exes are signed with a Certum code signing certificate
issued to Maussoft B.V. To check, right-click the file in Explorer, choose
Properties and open the "Digital Signatures" tab. SmartScreen may still warn
about a new release until enough people have downloaded it ("More info", "Run
anyway"). Do not run a file that is not signed by Maussoft B.V. The source and
the build script are in this repository, so you can also build the exe
yourself.

It runs on 64-bit Windows 10 and 11.

## Data

Settings (the level, the options, the window position and the game in
progress) are in `%APPDATA%\mine4win\settings.json`, and the statistics in
`statistics.json` next to it. The only network access is the update check you
start yourself.

mine4win keeps no log. When you record a problem in bugs4win, mine4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wixl msitools wine
    go install github.com/tc-hib/go-winres@latest

The icon, manifest (visual styles, DPI awareness) and version info are compiled
from `winres/` into `cmd/mine4win/rsrc_windows_<arch>.syso`, which is not
committed. `run.sh` and `release.sh` generate it.

    go test ./...
    ./run.sh

`run.sh` builds `mine4win.exe` and runs it with Wine. Wine has its own
`%APPDATA%`, so the settings there are kept apart from a real install.
`./run.sh --demo` opens it with a game that is under way, for screenshots: the
settings are the defaults, and nothing is read or saved.
`MINE4WIN_THEME=dark ./run.sh` shows the dark colours. Wine draws the menu bar
itself, always white, and has no dark menus.

`./screenshot.sh` makes the picture in this readme, with `--demo`
in Wine and the title bar of Windows 11 drawn around it.

The game, the layout of the window and the drawing of the tiles have no
Windows in them, so their tests run anywhere. To look at the tiles without
Windows:

    go run ./tools/preview light.png
    go run ./tools/preview dark.png dark 48

The figures are the SVG files in `internal/art/svg`, built into the exe. They
are black, with red for a second colour; the colours of the light and the dark
mode are in `internal/art/art.go`. They are drawn in the size that is needed
while the program runs.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh msi      # only build the MSI of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json` (`file_version`, as `major.minor.build.revision`; the
revision goes up on every release), runs the tests, builds
`dist/mine4win-<version>-amd64.msi`, the portable
`dist/mine4win-<version>-amd64.exe` and `dist/mine4win-<version>-arm64.exe`
and `dist/SHA256SUMS`, commits and pushes the version bump and creates the
GitHub release with those four files. wixl cannot build an arm64 MSI, so arm64
is only a portable exe. Besides the build tools above it needs the GitHub CLI
(`gh`). The installer is defined in `installer/mine4win.wxs`. `release.sh`
signs the exes and the MSI with
[ssctl](https://github.com/mevdschee/simplysign-go) and the Certum certificate
in SimplySign; run `ssctl login` first and log in with a token from the
SimplySign mobile app. SimplySign Desktop is not needed.

## Layout

- `internal/mines`: the game. No user interface, tested on any platform.
- `internal/layout`: where the field, the face and the counters are in a
  window of a size, and which cell is under the mouse.
- `internal/art`: the tiles and the face, drawn from SVG in any size, and
  their colours.
- `internal/ui`: the window. `board.go` is the field with the mouse, the
  keyboard and the animations, `app.go` the menus and the commands,
  `dialogs.go` Custom Field and Statistics, `theme.go` light and dark.
- `internal/stats`, `internal/config`, `internal/update`: the statistics, the
  settings and the update check.

## Credits

The SVG files are drawn with [oksvg](https://github.com/srwiley/oksvg) and
[rasterx](https://github.com/srwiley/rasterx) of Steven R Wiley (BSD
3-Clause).
