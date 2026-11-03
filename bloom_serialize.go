package main

import (
	"bytes"
	"encoding/binary"
	"errors"
)

func HashFunctionsFromSeeds(seeds [][]byte) []HashWithSeed {
	h := make([]HashWithSeed, len(seeds))
	for i, s := range seeds {
		h[i] = HashWithSeed{Seed: s}
	}
	return h
}
func (bf *BloomFilter) Serialize() []byte {
	buff := new(bytes.Buffer)
	binary.Write(buff, binary.BigEndian, uint64(bf.m))
	binary.Write(buff, binary.BigEndian, uint32(bf.k))
	for _, h := range bf.hashFuncts {
		buff.Write(h.Seed) //seed je uvek 4 bajta

	}
	buff.Write(bf.bits)
	return buff.Bytes()

}
func DeserializeBloomFilter(data []byte) (*BloomFilter, error) {
	if len(data) < 12 {
		return nil, errors.New("premalo podataka")
	}
	m := binary.BigEndian.Uint64(data[0:8])
	k := binary.BigEndian.Uint32(data[8:12])
	expected := 12 + uint64(k)*4 + (m+7)/8
	if uint64(len(data)) != expected {
		return nil, errors.New("neispravna velicina podataka")
	}
	seedsEnd := 12 + int(k)*4
	seeds := make([][]byte, k)
	for i := 0; i < int(k); i++ {
		start := 12 + i*4
		seeds[i] = append([]byte(nil), data[start:start+4]...)
	}
	return &BloomFilter{
		m:          uint(m),
		k:          uint(k),
		bits:       append([]byte(nil), data[seedsEnd:]...),
		hashFuncts: HashFunctionsFromSeeds(seeds),
	}, nil

}
