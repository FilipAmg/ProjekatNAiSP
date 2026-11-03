package main

import "math"

type CountMinSketch struct {
	m          uint
	k          uint
	table      [][]uint32
	hashFuncts []HashWithSeed
}

func CalculateCMSM(epsilon float64) uint {
	return uint(math.Ceil(math.E / epsilon))

}
func CalculateCMSK(delta float64) uint {
	return uint(math.Ceil(math.Log(1 / delta)))
}
func NewCountMinSketch(epsilon, delta float64) *CountMinSketch {
	m := CalculateCMSM(epsilon)
	k := CalculateCMSK(delta)
	table := make([][]uint32, k)
	for i := range table {
		table[i] = make([]uint32, m)
	}
	return &CountMinSketch{
		m:          m,
		k:          k,
		table:      table,
		hashFuncts: CreateHashFunctions(uint32(k)),
	}

}
func (cms *CountMinSketch) Add(key []byte) {
	for i, h := range cms.hashFuncts {
		j := h.Hash(key) % uint64(cms.m)
		cms.table[i][j]++
	}
}
func (cms *CountMinSketch) Estimate(key []byte) uint32 {
	min := uint32(math.MaxUint32)
	for i, h := range cms.hashFuncts {
		j := h.Hash(key) % uint64(cms.m)
		if cms.table[i][j] < min {
			min = cms.table[i][j]
		}
	}
	return min
}
