package main

import "errors"

func (hll *HLL) Serialize() []byte {
	buff := make([]byte, 0, 5+len(hll.reg))
	buff = append(buff, hll.p)
	buff = append(buff, hll.hash.Seed...)
	buff = append(buff, hll.reg...)
	return buff
}
func DeserializeHLL(data []byte) (*HLL, error) {
	if len(data) < 5 {
		return nil, errors.New("HLL:premalo podataka")
	}
	p := data[0]
	if p < HLL_MIN_PRECISION || p > HLL_MAX_PRECISION {
		return nil, errors.New("HLL:neispravna preciznost")
	}
	m := uint64(1) << p
	if uint64(len(data)) != 5+m {
		return nil, errors.New("HLL: neispravna velicina podataka")
	}
	return &HLL{
		m:    m,
		p:    p,
		reg:  append([]uint8(nil), data[5:]...),
		hash: HashWithSeed{Seed: append([]byte(nil), data[1:5]...)},
	}, nil

}
