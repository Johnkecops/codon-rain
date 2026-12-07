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

## Run

Binaries are in `dist/`. No installation is needed.

macOS (Apple Silicon):

```sh
cd dist
chmod +x codon-rain-macos-arm64
./codon-rain-macos-arm64
```

If macOS blocks the file because it is not notarized, run
`xattr -d com.apple.quarantine codon-rain-macos-arm64` once, or allow it in
System Settings > Privacy & Security.

Windows 10 or later: run `codon-rain-windows-amd64.exe` in Windows Terminal or PowerShell.

Check a binary against `dist/SHA256SUMS.txt` with `shasum -a 256 <file>` (macOS).

## Build from source

Go 1.21 or later. Standard library only, no modules to download.

```sh
go test ./...
go build -o codon-rain .
# cross-compile, for example:
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/codon-rain-windows-amd64.exe .
```

The binaries in `dist/` were built with go1.24.7 on linux/amd64.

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
- The macOS builds are cross-compiled and not notarized.

AI Assistance Disclaimer: This codebase was developed with the assistance of Claude Code. While the AI provided code generation, debugging, and structural support, the human developer maintains full responsibility for reviewing, testing, and maintaining all content and functionality
