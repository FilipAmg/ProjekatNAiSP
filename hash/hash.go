package hash

import (
	"crypto/md5"
	"encoding/binary"
	"time"
)

type HashWithSeed struct {
	Seed []byte
}

func (h HashWithSeed) Hash(data []byte) uint64 {
	fn := md5.New()
	fn.Write(data)
	fn.Write(h.Seed) // isto kao append(data, seed...), ali bez nuspojave na slajsu pozivaoca
	return binary.BigEndian.Uint64(fn.Sum(nil))
}

func CreateHashFunctions(k uint32) []HashWithSeed {
	h := make([]HashWithSeed, k)
	ts := uint32(time.Now().Unix())
	for i := uint32(0); i < k; i++ {
		seed := make([]byte, 4)
		binary.BigEndian.PutUint32(seed, ts+i)
		h[i] = HashWithSeed{Seed: seed}
	}
	return h
}

func FromSeeds(seeds [][]byte) []HashWithSeed {
	h := make([]HashWithSeed, len(seeds))
	for i, s := range seeds {
		h[i] = HashWithSeed{Seed: s}
	}
	return h
}
