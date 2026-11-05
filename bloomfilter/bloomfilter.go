package bloomfilter

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"

	"ProjekatNAISP/hash"
)

var (
	ErrInvalidParams = errors.New("bloomfilter: expectedElements mora biti > 0, a falsePositiveRate izmedju 0 i 1")
	ErrIncompatible  = errors.New("bloomfilter: filteri imaju razlicite parametre ili hash funkcije")
	ErrCorrupted     = errors.New("bloomfilter: neispravni podaci")
)

type BloomFilter struct {
	m         uint64
	k         uint32
	bits      []byte
	hashFuncs []hash.HashWithSeed
}

func calculateM(n int, p float64) uint64 {
	m := math.Ceil(float64(n) * math.Abs(math.Log(p)) / (math.Ln2 * math.Ln2))
	if m < 1 {
		m = 1
	}
	return uint64(m)
}

func calculateK(n int, m uint64) uint32 {
	k := math.Ceil(float64(m) / float64(n) * math.Ln2)
	if k < 1 {
		k = 1
	}
	return uint32(k)
}

func New(expectedElements int, falsePositiveRate float64) (*BloomFilter, error) {
	if expectedElements <= 0 || falsePositiveRate <= 0 || falsePositiveRate >= 1 {
		return nil, ErrInvalidParams
	}
	m := calculateM(expectedElements, falsePositiveRate)
	k := calculateK(expectedElements, m)
	return &BloomFilter{
		m:         m,
		k:         k,
		bits:      make([]byte, (m+7)/8),
		hashFuncs: hash.CreateHashFunctions(k),
	}, nil
}

func (bf *BloomFilter) M() uint64 { return bf.m }
func (bf *BloomFilter) K() uint32 { return bf.k }

func (bf *BloomFilter) Add(key []byte) {
	for _, h := range bf.hashFuncs {
		i := h.Hash(key) % bf.m
		bf.bits[i/8] |= 1 << (i % 8)
	}
}

func (bf *BloomFilter) Contains(key []byte) bool {
	for _, h := range bf.hashFuncs {
		i := h.Hash(key) % bf.m
		if bf.bits[i/8]&(1<<(i%8)) == 0 {
			return false
		}
	}
	return true
}

// Merge ubacuje other u bf (OR nad bitovima).
// Radi samo ako su m, k i seed-ovi identicni.
func (bf *BloomFilter) Merge(other *BloomFilter) error {
	if bf.m != other.m || bf.k != other.k {
		return ErrIncompatible
	}
	for i := range bf.hashFuncs {
		if !bytes.Equal(bf.hashFuncs[i].Seed, other.hashFuncs[i].Seed) {
			return ErrIncompatible
		}
	}
	for i := range bf.bits {
		bf.bits[i] |= other.bits[i]
	}
	return nil
}

// Format: m (8) | k (4) | seed-ovi (k*4) | bit-niz
func (bf *BloomFilter) Serialize() []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, bf.m)
	binary.Write(buf, binary.BigEndian, bf.k)
	for _, h := range bf.hashFuncs {
		buf.Write(h.Seed)
	}
	buf.Write(bf.bits)
	return buf.Bytes()
}

func Deserialize(data []byte) (*BloomFilter, error) {
	if len(data) < 12 {
		return nil, ErrCorrupted
	}
	m := binary.BigEndian.Uint64(data[0:8])
	k := binary.BigEndian.Uint32(data[8:12])

	// zastita od besmislenih vrednosti i prevelikih alokacija
	n := uint64(len(data))
	if m == 0 || k == 0 || uint64(k) > n/4 || m > n*8 {
		return nil, ErrCorrupted
	}
	seedsEnd := 12 + uint64(k)*4
	if n != seedsEnd+(m+7)/8 {
		return nil, ErrCorrupted
	}

	seeds := make([][]byte, k)
	for i := range seeds {
		start := 12 + i*4
		seeds[i] = append([]byte(nil), data[start:start+4]...)
	}

	return &BloomFilter{
		m:         m,
		k:         k,
		bits:      append([]byte(nil), data[seedsEnd:]...),
		hashFuncs: hash.FromSeeds(seeds),
	}, nil
}
