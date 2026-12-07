# Codon Rain

A terminal game to practise the standard genetic code (NCBI translation table 1).
mRNA codons fall down the screen. Type the one-letter amino acid before the codon
reaches the bottom.

## Rules

| Event | Effect |
|---|---|
| Correct amino acid letter | +10, the lowest matching codon is removed |
| `*` on a stop codon (UAA, UAG, UGA) | +30 |
| Wrong amino acid letter | -5 |
| Codon reaches the bottom | -1 life (3 lives at start) |
| Every 10 correct answers | +1 level, faster fall, more codons |
| `Esc` or `Ctrl+C` | Quit |

The end screen lists the codons you missed, with the correct answer.

## No binaries in this repository

> **This repository has source code only. It has no compiled binary and no
> release download. You must build the game yourself.** The build takes
> a few seconds and needs only the Go toolchain.

## Build from source

### What you need

- Go 1.21 or later. Check with `go version`.
- No other library. The game uses only the Go standard library, so the build
  downloads nothing.
- The source code: `git clone https://github.com/Johnkecops/codon-rain.git`,
  or use **Code > Download ZIP** on GitHub and extract it. The ZIP folder is
  named `codon-rain-main`, so use that name in the `cd` commands below.

### Linux

1. Install Go. Some distribution packages (for example `golang-go` on
   Ubuntu 22.04) are older than 1.21, so check the version. If it is too old,
   install the official archive from <https://go.dev/dl/>:

   ```sh
   sudo rm -rf /usr/local/go
   sudo tar -C /usr/local -xzf go<VERSION>.linux-amd64.tar.gz
   export PATH=$PATH:/usr/local/go/bin   # add this line to ~/.profile
   go version
   ```

2. Build, test and run:

   ```sh
   cd codon-rain
   go test ./...
   go build -o codon-rain .
   ./codon-rain
   ```

### macOS

1. Install Go with the `.pkg` installer from <https://go.dev/dl/>
   (choose ARM64 for Apple Silicon, x86-64 for Intel), or with Homebrew:

   ```sh
   brew install go
   go version
   ```

2. Build, test and run in Terminal:

   ```sh
   cd codon-rain
   go test ./...
   go build -o codon-rain .
   ./codon-rain
   ```

   A binary that you build on your own Mac is not quarantined, so macOS
   does not block it.

### Windows (10 or later)

1. Install Go with the `.msi` installer from <https://go.dev/dl/>.
   Open a new PowerShell window after the installation, then run `go version`.

2. Build, test and run in PowerShell or Windows Terminal:

   ```powershell
   cd codon-rain
   go test ./...
   go build -o codon-rain.exe .
   .\codon-rain.exe
   ```

### Build for another operating system

Go can build for another platform from any of the three systems. Set `GOOS`
and `GOARCH` for one command.

| Target | `GOOS` | `GOARCH` |
|---|---|---|
| Linux, x86-64 | `linux` | `amd64` |
| macOS, Apple Silicon | `darwin` | `arm64` |
| macOS, Intel | `darwin` | `amd64` |
| Windows, x86-64 | `windows` | `amd64` |

Linux or macOS shell:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o codon-rain.exe .
```

PowerShell:

```powershell
$env:GOOS="darwin"; $env:GOARCH="arm64"
go build -trimpath -ldflags="-s -w" -o codon-rain-macos .
Remove-Item Env:GOOS, Env:GOARCH
```

`-trimpath -ldflags="-s -w"` is optional. It removes local paths and debug
data and makes the file smaller (about 1.7 MB).

A macOS binary that is built on another computer and then downloaded gets
a quarantine flag. Remove it once with `xattr -d com.apple.quarantine <file>`,
or allow the file in System Settings > Privacy & Security.

## Run

Use a terminal window of at least 45 columns x 24 rows. Start the binary from
that terminal, not with a double-click.

## Files

| File | Content |
|---|---|
| `codon.go` | 64-codon table and `Translate` |
| `game.go` | Game rules (pure functions, no terminal code) |
| `game_test.go` | Tests for the codon table and the rules |
| `main.go` | Drawing, key input, game loop |
| `term_unix.go` | Raw key mode on macOS and Linux with `stty` |
| `term_windows.go` | Raw key mode on Windows with kernel32 console calls |

## Known limits

- Fixed 40 x 20 playfield. The terminal must be at least 45 columns x 24 rows.
- The Windows build compiles but is not tested on a real Windows console.
- The game is tested with go1.24.7. The minimum version (1.21) comes from
  `go.mod` and is not tested.

AI Assistance Disclaimer: This codebase was developed with the assistance of Claude Code. While the AI provided code generation, debugging, and structural support, the human developer maintains full responsibility for reviewing, testing, and maintaining all content and functionality
