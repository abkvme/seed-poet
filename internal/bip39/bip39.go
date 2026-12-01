// Package bip39 validates mnemonics against the BIP39 English wordlist,
// including the checksum carried in the last word.
package bip39

import (
	"crypto/sha256"
	"fmt"

	"github.com/abkvme/seed-poet/v2/internal/wordlist"
)

var index = func() map[string]int {
	m := make(map[string]int, len(wordlist.BIP39Words))
	for i, w := range wordlist.BIP39Words {
		m[w] = i
	}
	return m
}()

// Index returns the position of word in the BIP39 English wordlist.
func Index(word string) (int, bool) {
	i, ok := index[word]
	return i, ok
}

// Validate reports whether words form a valid BIP39 mnemonic: a supported
// length (12, 15, 18, 21 or 24), every word in the list, and a correct checksum.
func Validate(words []string) error {
	n := len(words)
	if n < 12 || n > 24 || n%3 != 0 {
		return fmt.Errorf("bip39: unsupported word count %d", n)
	}
	totalBits := n * 11
	csBits := totalBits / 33
	entBits := totalBits - csBits

	bits := make([]byte, 0, totalBits)
	for _, w := range words {
		i, ok := index[w]
		if !ok {
			return fmt.Errorf("bip39: %q is not in the wordlist", w)
		}
		for b := 10; b >= 0; b-- {
			bits = append(bits, byte(i>>b)&1)
		}
	}

	entropy := make([]byte, entBits/8)
	for i := 0; i < entBits; i++ {
		entropy[i/8] |= bits[i] << (7 - i%8)
	}
	sum := sha256.Sum256(entropy)
	for i := 0; i < csBits; i++ {
		if (sum[i/8]>>(7-i%8))&1 != bits[entBits+i] {
			return fmt.Errorf("bip39: checksum mismatch")
		}
	}
	return nil
}

// FinalWords returns every word that completes words (11, 14, 17, 20 or 23
// BIP39 words) into a valid mnemonic, in wordlist order. The last word carries
// the final 11-c entropy bits plus a c-bit checksum, so there are 2^(11-c)
// answers: 128 for 12 words, 8 for 24 words.
func FinalWords(words []string) ([]string, error) {
	n := len(words) + 1
	if n < 12 || n > 24 || n%3 != 0 {
		return nil, fmt.Errorf("bip39: need 11, 14, 17, 20 or 23 words, got %d", len(words))
	}
	totalBits := n * 11
	csBits := totalBits / 33
	entBits := totalBits - csBits
	freeBits := 11 - csBits

	bits := make([]byte, 0, totalBits)
	for _, w := range words {
		i, ok := index[w]
		if !ok {
			return nil, fmt.Errorf("bip39: %q is not in the wordlist", w)
		}
		for b := 10; b >= 0; b-- {
			bits = append(bits, byte(i>>b)&1)
		}
	}
	// csBits <= 8, so the checksum is the top bits of the first hash byte.
	out := make([]string, 0, 1<<freeBits)
	entropy := make([]byte, entBits/8)
	for r := 0; r < 1<<freeBits; r++ {
		clear(entropy)
		for i := 0; i < entBits; i++ {
			var bit byte
			if i < len(words)*11 {
				bit = bits[i]
			} else {
				bit = byte(r>>(freeBits-1-(i-len(words)*11))) & 1
			}
			entropy[i/8] |= bit << (7 - i%8)
		}
		sum := sha256.Sum256(entropy)
		cs := int(sum[0]) >> (8 - csBits)
		out = append(out, wordlist.BIP39Words[r<<csBits|cs])
	}
	clear(entropy)
	return out, nil
}
