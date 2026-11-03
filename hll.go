package main

import "errors"

func NewHLL(p uint8) (*HLL, error) {
	if p < HLL_MIN_PRECISION || p > HLL_MAX_PRECISION {
		return nil, errors.New("HLL:preciznost mora biti izmedju 4 i 16")
	}
	m := uint64(1) << p
	return &HLL{
		m:    m,
		p:    p,
		reg:  make([]uint8, m),
		hash: CreateHashFunctions(1)[0],
	}, nil

}
func (hll *HLL) Add(key []byte) {
	h := hll.hash.Hash(key)
	i := firstKbits(h, uint64(hll.p))
	v := uint8(trailingZeroBits(h) + 1)
	if v > hll.reg[i] {
		hll.reg[i] = v
	}
}
