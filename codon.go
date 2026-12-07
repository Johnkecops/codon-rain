// Codon table: standard genetic code, NCBI translation table 1, mRNA alphabet.
package main

const bases = "UCAG"

// aminoAcids lists the one-letter product of each codon in UCAG x UCAG x UCAG
// order (first, second, third base). '*' is a stop codon.
const aminoAcids = "FFLLSSSSYY**CC*WLLLLPPPPHHQQRRRRIIIMTTTTNNKKSSRRVVVVAAAADDEEGGGG"

// Codons holds all 64 codons in table order.
var Codons = func() []string {
	c := make([]string, 0, 64)
	for _, a := range bases {
		for _, b := range bases {
			for _, d := range bases {
				c = append(c, string([]rune{a, b, d}))
			}
		}
	}
	return c
}()

// Translate returns the amino acid letter for a codon, or 0 if the codon is not valid.
func Translate(codon string) byte {
	for i, c := range Codons {
		if c == codon {
			return aminoAcids[i]
		}
	}
	return 0
}
