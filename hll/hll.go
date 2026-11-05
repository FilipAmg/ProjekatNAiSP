package hll

import (
	"bytes"
	"errors"
	"math"
	"math/bits"

	"ProjekatNAISP/hash"
)

const (
	MinPrecision = 4
	MaxPrecision = 16
)

var (
	ErrInvalidParams = errors.New("hll: preciznost mora biti izmedju 4 i 16")
	ErrIncompatible  = errors.New("hll: strukture imaju razlicitu preciznost ili hash funkciju")
	ErrCorrupted     = errors.New("hll: neispravni podaci")
)

type HLL struct {
	m    uint64
	p    uint8
	reg  []uint8
	hash hash.HashWithSeed
}

func New(p uint8) (*HLL, error) {
	if p < MinPrecision || p > MaxPrecision {
		return nil, ErrInvalidParams
	}
	m := uint64(1) << p
	return &HLL{
		m:    m,
		p:    p,
		reg:  make([]uint8, m),
		hash: hash.CreateHashFunctions(1)[0],
	}, nil
}

func (h *HLL) M() uint64 { return h.m }
func (h *HLL) P() uint8  { return h.p }

func (h *HLL) Add(key []byte) {
	x := h.hash.Hash(key)
	i := x >> (64 - uint64(h.p)) // prvih p bitova bira registar

	// vrednost = broj zavrsnih nula + 1; ne brojimo bitove koji su izabrali registar
	tz := bits.TrailingZeros64(x)
	if maxTz := 64 - int(h.p); tz > maxTz {
		tz = maxTz
	}
	v := uint8(tz + 1)

	if v > h.reg[i] {
		h.reg[i] = v
	}
}

func (h *HLL) emptyCount() int {
	n := 0
	for _, v := range h.reg {
		if v == 0 {
			n++
		}
	}
	return n
}

func (h *HLL) Estimate() float64 {
	sum := 0.0
	for _, v := range h.reg {
		sum += math.Ldexp(1, -int(v)) // 2^(-v)
	}

	m := float64(h.m)
	alpha := 0.7213 / (1.0 + 1.079/m)
	estimation := alpha * m * m / sum

	if estimation <= 2.5*m { // small range correction
		if empty := h.emptyCount(); empty > 0 {
			estimation = m * math.Log(m/float64(empty))
		}
	} else if estimation > math.Pow(2, 32)/30.0 { // large range correction
		estimation = -math.Pow(2, 32) * math.Log(1.0-estimation/math.Pow(2, 32))
	}
	return estimation
}

// Merge uzima maksimum po registru.
// Radi samo ako su p i seed identicni.
func (h *HLL) Merge(other *HLL) error {
	if h.p != other.p || !bytes.Equal(h.hash.Seed, other.hash.Seed) {
		return ErrIncompatible
	}
	for i := range h.reg {
		if other.reg[i] > h.reg[i] {
			h.reg[i] = other.reg[i]
		}
	}
	return nil
}

// Format: p (1) | seed (4) | registri (m)
func (h *HLL) Serialize() []byte {
	buf := make([]byte, 0, 5+len(h.reg))
	buf = append(buf, h.p)
	buf = append(buf, h.hash.Seed...)
	buf = append(buf, h.reg...)
	return buf
}

func Deserialize(data []byte) (*HLL, error) {
	if len(data) < 5 {
		return nil, ErrCorrupted
	}
	p := data[0]
	if p < MinPrecision || p > MaxPrecision {
		return nil, ErrCorrupted
	}
	m := uint64(1) << p
	if uint64(len(data)) != 5+m {
		return nil, ErrCorrupted
	}
	// registar ne moze biti veci od 64-p+1
	maxVal := uint8(64 - p + 1)
	for _, v := range data[5:] {
		if v > maxVal {
			return nil, ErrCorrupted
		}
	}
	return &HLL{
		m:    m,
		p:    p,
		reg:  append([]uint8(nil), data[5:]...),
		hash: hash.HashWithSeed{Seed: append([]byte(nil), data[1:5]...)},
	}, nil
}
