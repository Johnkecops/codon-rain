// Codon Rain: a terminal game to practise the standard genetic code.
// Author: Dr. Arli Aditya Parikesit, 2026 (code drafted with Claude Code).
// Codons fall down the screen. Type the one-letter amino acid, or * for a stop codon.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const frame = 50 * time.Millisecond

func draw(g *Game) {
	var b strings.Builder
	b.WriteString("\x1b[H\x1b[2J") // cursor home, clear screen
	fmt.Fprintf(&b, " CODON RAIN   Score %-5d Lives %d  Level %d\r\n", g.Score, g.Lives, g.Level)
	rows := make([][]byte, Height)
	for i := range rows {
		rows[i] = []byte(strings.Repeat(" ", Width))
	}
	for _, d := range g.Drops {
		copy(rows[int(d.Y)][d.X:], d.Codon)
	}
	line := " +" + strings.Repeat("-", Width) + "+\r\n"
	b.WriteString(line)
	for _, r := range rows {
		fmt.Fprintf(&b, " |%s|\r\n", r)
	}
	b.WriteString(line)
	b.WriteString(" Type the amino acid letter. * = stop codon. Esc = quit.\r\n")
	os.Stdout.WriteString(b.String())
}

func summary(g *Game) {
	fmt.Printf("\nGame ended. Score %d, level %d, correct answers %d.\n", g.Score, g.Level, g.Correct)
	if len(g.Missed) == 0 {
		return
	}
	fmt.Println("Missed codons:")
	seen := map[string]bool{}
	for _, c := range g.Missed {
		if !seen[c] {
			seen[c] = true
			fmt.Printf("  %s -> %c\n", c, Translate(c))
		}
	}
}

func main() {
	restore, err := rawMode()
	if err != nil {
		fmt.Fprintln(os.Stderr, "codon-rain: needs an interactive terminal:", err)
		os.Exit(1)
	}
	g := NewGame(time.Now().UnixNano())
	keys := make(chan []byte)
	go func() {
		buf := make([]byte, 16)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				close(keys)
				return
			}
			keys <- append([]byte(nil), buf[:n]...)
		}
	}()

	os.Stdout.WriteString("\x1b[?25l") // hide cursor
	tick := time.NewTicker(frame)
	last := time.Now()
loop:
	for !g.Over() {
		select {
		case k, ok := <-keys:
			// Esc alone or Ctrl+C quits; longer Esc sequences (arrow keys) are ignored.
			if !ok || (k[0] == 0x1b && len(k) == 1) || k[0] == 3 {
				break loop
			}
			if k[0] == 0x1b {
				continue
			}
			for _, c := range k {
				g.Press(rune(c))
			}
		case now := <-tick.C:
			g.Tick(now.Sub(last).Seconds())
			last = now
			draw(g)
		}
	}
	tick.Stop()
	os.Stdout.WriteString("\x1b[?25h") // show cursor
	restore()
	summary(g)
}
