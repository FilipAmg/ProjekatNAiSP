package main

import (
	"bytes"
	"encoding/binary"
	"errors"
)

func (cms *CountMinSketch) Serialize() []byte {
	buff := new(bytes.Buffer)
	binary.Write(buff, binary.BigEndian, uint64(cms.m))
	binary.Write(buff, binary.BigEndian, uint32(cms.k))
	for _, h := range cms.hashFuncts {
		buff.Write(h.Seed) //seed je uvek 4 bajta
	}
	for i := range cms.table {
		for j := range cms.table[i] {
			binary.Write(buff, binary.BigEndian, cms.table[i][j])
		}
	}
	return buff.Bytes()
}
func DeserializeCountMinSketch(data []byte) (*CountMinSketch, error) {
	if len(data) < 12 {
		return nil, errors.New("CMS:premalo podataka")
	}
	m := binary.BigEndian.Uint64(data[0:8])
	k := binary.BigEndian.Uint32(data[8:12])

	// zastita od besmislenih vrednosti (i od ogromne alokacije)
	if m == 0 || k == 0 || m > uint64(len(data)) || uint64(k) > uint64(len(data)) {
		return nil, errors.New("cms: neispravne vrednosti")
	}
	expected := 12 + uint64(k)*4 + uint64(k)*m*4
	if uint64(len(data)) != expected {
		return nil, errors.New("Cms:neispravna velicina podataka")
	}
	pos := 12
	seeds := make([][]byte, k)
	for i := 0; i < int(k); i++ {
		seeds[i] = append([]byte(nil), data[pos:pos+4]...)
		pos += 4
	}
	table := make([][]uint32, k)
	for i := 0; i < int(k); i++ {
		table[i] = make([]uint32, m)
		for j := 0; j < int(m); j++ {
			table[i][j] = binary.BigEndian.Uint32(data[pos : pos+4])
			pos += 4
		}
	}
	return &CountMinSketch{
		m:          uint(m),
		k:          uint(k),
		table:      table,
		hashFuncts: HashFunctionsFromSeeds(seeds),
	}, nil
}
