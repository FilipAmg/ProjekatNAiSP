package main

type BloomFilter struct {
	m          uint
	k          uint
	bits       []byte
	hashFuncts []HashWithSeed
}

func NewBloomFilter(expectedElements int, falsePositiveRate float64) *BloomFilter {
	m := CalculateM(expectedElements, falsePositiveRate)
	k := CalculateK(expectedElements, m)
	return &BloomFilter{
		m:          m,
		k:          k,
		bits:       make([]byte, (m+7)/8),
		hashFuncts: CreateHashFunctions(uint32(k)),
	}

}
func (bf *BloomFilter) Add(key []byte) {
	for _, h := range bf.hashFuncts {
		i := h.Hash(key) % uint64(bf.m)
		bf.bits[i/8] |= 1 << (i % 8)
	}

}
func (bf *BloomFilter) Contains(key []byte) bool {
	for _, h := range bf.hashFuncts {
		i := h.Hash(key) % uint64(bf.m)
		if bf.bits[i/8]&(1<<(i%8)) == 0 {
			return false
		}
	}
	return true
}
