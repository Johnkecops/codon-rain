package main

import "testing"

func TestCodonTable(t *testing.T) {
	if len(Codons) != 64 || len(aminoAcids) != 64 {
		t.Fatalf("want 64 codons, got %d codons and %d products", len(Codons), len(aminoAcids))
	}
	count := map[byte]int{}
	for _, c := range Codons {
		count[Translate(c)]++
	}
	if len(count) != 21 { // 20 amino acids + stop
		t.Errorf("want 21 symbols, got %d", len(count))
	}
	want := map[byte]int{'*': 3, 'L': 6, 'S': 6, 'R': 6, 'M': 1, 'W': 1, 'I': 3, 'G': 4}
	for aa, n := range want {
		if count[aa] != n {
			t.Errorf("%c: want %d codons, got %d", aa, n, count[aa])
		}
	}
	for codon, aa := range map[string]byte{
		"AUG": 'M', "UGG": 'W', "UAA": '*', "UAG": '*', "UGA": '*',
		"UUU": 'F', "GGG": 'G', "AAA": 'K', "CAU": 'H', "GAU": 'D', "UGU": 'C',
	} {
		if got := Translate(codon); got != aa {
			t.Errorf("%s: want %c, got %c", codon, aa, got)
		}
	}
	if Translate("XYZ") != 0 {
		t.Error("invalid codon must return 0")
	}
}

func quiet() *Game { g := NewGame(1); g.wait = 1e9; return g }

func TestPressRules(t *testing.T) {
	g := quiet()
	g.Drops = []Drop{{"AUG", 0, 2}, {"AUG", 5, 7}, {"UAA", 9, 1}}

	if !g.Press('m') || g.Score != 10 || len(g.Drops) != 2 || g.Drops[0].Y != 2 {
		t.Fatalf("hit must remove the lowest AUG and add 10: %+v score %d", g.Drops, g.Score)
	}
	if !g.Press('*') || g.Score != 40 {
		t.Fatalf("stop codon must add 30, score %d", g.Score)
	}
	if g.Press('W') || g.Score != 35 || len(g.Drops) != 1 || g.Lives != 3 {
		t.Fatalf("wrong key must remove 5 points only, score %d", g.Score)
	}
	if g.Press(' ') || g.Press('B') || g.Score != 35 {
		t.Fatal("non amino acid keys must be ignored")
	}
}

func TestMissAndGameOver(t *testing.T) {
	g := quiet()
	for i := 0; i < StartLives; i++ {
		g.Drops = []Drop{{"GGG", 0, Height - 0.5}}
		g.Tick(1)
	}
	if !g.Over() || len(g.Missed) != 3 || g.Missed[0] != "GGG" {
		t.Fatalf("want game over after 3 misses: lives %d missed %v", g.Lives, g.Missed)
	}
}

func TestLevelUpAndSpawn(t *testing.T) {
	g := quiet()
	for i := 0; i < PerLevel; i++ {
		g.Drops = []Drop{{"UUU", 0, 0}}
		g.Press('F')
	}
	if g.Level != 2 {
		t.Fatalf("want level 2, got %d", g.Level)
	}
	g = NewGame(1)
	g.Tick(0.01)
	if len(g.Drops) != 1 || Translate(g.Drops[0].Codon) == 0 {
		t.Fatalf("first tick must spawn one valid codon: %+v", g.Drops)
	}
}
