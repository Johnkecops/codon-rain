// Game rules. Pure state changes, no terminal code, so the tests can run headless.
package main

import (
	"math/rand"
	"strings"
)

const (
	Width        = 40 // playfield columns
	Height       = 20 // playfield rows
	StartLives   = 3
	PerLevel     = 10 // correct answers per level
	PointsSense  = 10
	PointsStop   = 30
	PenaltyWrong = 5
)

type Drop struct {
	Codon string
	X     int
	Y     float64
}

type Game struct {
	Drops   []Drop
	Score   int
	Lives   int
	Level   int
	Correct int
	Missed  []string
	wait    float64 // seconds until the next spawn
	rng     *rand.Rand
}

func NewGame(seed int64) *Game {
	return &Game{Lives: StartLives, Level: 1, rng: rand.New(rand.NewSource(seed))}
}

// speed in rows per second; interval in seconds between spawns.
func (g *Game) speed() float64 { return 1.0 + 0.4*float64(g.Level-1) }
func (g *Game) interval() float64 {
	return max(0.5, 2.0-0.15*float64(g.Level-1))
}

func (g *Game) Over() bool { return g.Lives <= 0 }

// Tick moves the drops by dt seconds, removes the drops that reach the bottom,
// and spawns a new drop when the timer ends.
func (g *Game) Tick(dt float64) {
	kept := g.Drops[:0]
	for _, d := range g.Drops {
		d.Y += g.speed() * dt
		if d.Y >= Height {
			g.Lives--
			g.Missed = append(g.Missed, d.Codon)
			continue
		}
		kept = append(kept, d)
	}
	g.Drops = kept

	g.wait -= dt
	if g.wait <= 0 {
		g.Drops = append(g.Drops, Drop{Codons[g.rng.Intn(64)], g.rng.Intn(Width - 3), 0})
		g.wait = g.interval()
	}
}

// Press handles one key. A correct key removes the lowest drop with that amino acid.
// Keys that are not amino acid symbols are ignored. It returns true on a hit.
func (g *Game) Press(r rune) bool {
	k := strings.ToUpper(string(r))
	if len(k) != 1 || !strings.Contains(aminoAcids, k) {
		return false
	}
	best := -1
	for i, d := range g.Drops {
		if Translate(d.Codon) == k[0] && (best < 0 || d.Y > g.Drops[best].Y) {
			best = i
		}
	}
	if best < 0 {
		g.Score -= PenaltyWrong
		return false
	}
	g.Drops = append(g.Drops[:best], g.Drops[best+1:]...)
	if k == "*" {
		g.Score += PointsStop
	} else {
		g.Score += PointsSense
	}
	g.Correct++
	g.Level = 1 + g.Correct/PerLevel
	return true
}
