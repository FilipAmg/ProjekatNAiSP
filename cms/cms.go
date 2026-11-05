package cms

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"

	"ProjekatNAISP/hash"
)

var (
	ErrInvalidParams = errors.New("cms: epsilon i delta moraju biti izmedju 0 i 1")
	ErrIncompatible  = errors.New("cms: sketch-evi imaju razlicite parametre ili hash funkcije")
	ErrCorrupted     = errors.New("cms: neispravni podaci")
)

type CountMinSketch struct {
	m         uint64
	k         uint32
	table     [][]uint32
	hashFuncs []hash.HashWithSeed
}

func calculateM(epsilon float64) uint64 {
	m := math.Ceil(math.E / epsilon)
	if m < 1 {
		m = 1
	}
	return uint64(m)
}

func calculateK(delta float64) uint32 {
	k := math.Ceil(math.Log(1 / delta))
	if k < 1 {
		k = 1
	}
	return uint32(k)
}

func New(epsilon, delta float64) (*CountMinSketch, error) {
	if epsilon <= 0 || epsilon >= 1 || delta <= 0 || delta >= 1 {
		return nil, ErrInvalidParams
	}
	m := calculateM(epsilon)
	k := calculateK(delta)

	table := make([][]uint32, k)
	for i := range table {
		table[i] = make([]uint32, m)
	}
	return &CountMinSketch{
		m:         m,
		k:         k,
		table:     table,
		hashFuncs: hash.CreateHashFunctions(k),
	}, nil
}

func (cms *CountMinSketch) M() uint64 { return cms.m }
func (cms *CountMinSketch) K() uint32 { return cms.k }

func (cms *CountMinSketch) Add(key []byte) {
	for i, h := range cms.hashFuncs {
		j := h.Hash(key) % cms.m
		if cms.table[i][j] < math.MaxUint32 { // zastita od overflow-a
			cms.table[i][j]++
		}
	}
}

func (cms *CountMinSketch) Estimate(key []byte) uint32 {
	min := uint32(math.MaxUint32)
	for i, h := range cms.hashFuncs {
		j := h.Hash(key) % cms.m
		if cms.table[i][j] < min {
			min = cms.table[i][j]
		}
	}
	return min
}

// Merge sabira brojace ćeliju po ćeliju.
// Radi samo ako su m, k i seed-ovi identicni.
func (cms *CountMinSketch) Merge(other *CountMinSketch) error {
	if cms.m != other.m || cms.k != other.k {
		return ErrIncompatible
	}
	for i := range cms.hashFuncs {
		if !bytes.Equal(cms.hashFuncs[i].Seed, other.hashFuncs[i].Seed) {
			return ErrIncompatible
		}
	}
	for i := range cms.table {
		for j := range cms.table[i] {
			sum := uint64(cms.table[i][j]) + uint64(other.table[i][j])
			if sum > math.MaxUint32 {
				sum = math.MaxUint32
			}
			cms.table[i][j] = uint32(sum)
		}
	}
	return nil
}

// Format: m (8) | k (4) | seed-ovi (k*4) | brojaci (k*m*4)
func (cms *CountMinSketch) Serialize() []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, cms.m)
	binary.Write(buf, binary.BigEndian, cms.k)
	for _, h := range cms.hashFuncs {
		buf.Write(h.Seed)
	}
	for i := range cms.table {
		for j := range cms.table[i] {
			binary.Write(buf, binary.BigEndian, cms.table[i][j])
		}
	}
	return buf.Bytes()
}

func Deserialize(data []byte) (*CountMinSketch, error) {
	if len(data) < 12 {
		return nil, ErrCorrupted
	}
	m := binary.BigEndian.Uint64(data[0:8])
	k := binary.BigEndian.Uint32(data[8:12])

	n := uint64(len(data))
	if m == 0 || k == 0 || m > n/4 || uint64(k) > n/4 {
		return nil, ErrCorrupted
	}
	// m*k*4 moze da prekoraci uint64 kod pokvarenih podataka, pa proveravamo deljenjem
	if uint64(k) > n/(m*4) {
		return nil, ErrCorrupted
	}
	if n != 12+uint64(k)*4+uint64(k)*m*4 {
		return nil, ErrCorrupted
	}

	pos := 12
	seeds := make([][]byte, k)
	for i := range seeds {
		seeds[i] = append([]byte(nil), data[pos:pos+4]...)
		pos += 4
	}

	table := make([][]uint32, k)
	for i := range table {
		table[i] = make([]uint32, m)
		for j := range table[i] {
			table[i][j] = binary.BigEndian.Uint32(data[pos : pos+4])
			pos += 4
		}
	}
	return &CountMinSketch{
		m:         m,
		k:         k,
		table:     table,
		hashFuncs: hash.FromSeeds(seeds),
	}, nil
}
