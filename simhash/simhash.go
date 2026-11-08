package simhash

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"strings"
	"unicode"

	"ProjekatNAISP/hash"
)

var ErrCorrupted = errors.New("simhash: neispravni podaci")

// Fiksan seed: isti tekst mora uvek da da isti fingerprint, i posle restarta.
var hasher = hash.HashWithSeed{Seed: []byte{0, 0, 0, 0}}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Fingerprint racuna 64-bitni SimHash teksta.
func Fingerprint(text string) uint64 {
	weights := make(map[string]int)
	for _, w := range tokenize(text) {
		weights[w]++
	}

	var v [64]int
	for word, weight := range weights {
		h := hasher.Hash([]byte(word))
		for i := 0; i < 64; i++ {
			if h&(1<<uint(i)) != 0 {
				v[i] += weight
			} else {
				v[i] -= weight
			}
		}
	}

	var fp uint64
	for i := 0; i < 64; i++ {
		if v[i] > 0 {
			fp |= 1 << uint(i)
		}
	}
	return fp
}

// Distance vraca Hemingovu udaljenost (broj razlicitih bitova).
func Distance(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

// Serialize: 8 bajtova, big endian.
func Serialize(fp uint64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, fp)
	return buf
}

func Deserialize(data []byte) (uint64, error) {
	if len(data) != 8 {
		return 0, ErrCorrupted
	}
	return binary.BigEndian.Uint64(data), nil
}
