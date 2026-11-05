package hll

import (
	"fmt"
	"math"
	"testing"
)

func within(got, want, tolerance float64) bool {
	return math.Abs(got-want)/want <= tolerance
}

func TestEmpty(t *testing.T) {
	h, _ := New(10)
	if got := h.Estimate(); got != 0 {
		t.Errorf("prazan HLL: ocekivano 0, dobijeno %v", got)
	}
}

func TestEstimate(t *testing.T) {
	h, err := New(12) // standardna greska ~1.6%
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10000; i++ {
		h.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	if got := h.Estimate(); !within(got, 10000, 0.10) {
		t.Errorf("procena %v predaleko od 10000", got)
	}
}

func TestDuplicatesDontChangeEstimate(t *testing.T) {
	h, _ := New(10)
	for i := 0; i < 1000; i++ {
		h.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	before := h.Estimate()
	for i := 0; i < 1000; i++ {
		h.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	if after := h.Estimate(); after != before {
		t.Errorf("duplikati su promenili procenu: %v -> %v", before, after)
	}
}

func TestInvalidParams(t *testing.T) {
	for _, p := range []uint8{0, 3, 17, 255} {
		if _, err := New(p); err == nil {
			t.Errorf("New(%d) treba da vrati gresku", p)
		}
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	h, _ := New(10)
	for i := 0; i < 5000; i++ {
		h.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	h2, err := Deserialize(h.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if h2.Estimate() != h.Estimate() {
		t.Errorf("procene se razlikuju: %v vs %v", h.Estimate(), h2.Estimate())
	}
	// isti seed: dodavanje istog elementa ne sme da menja procenu
	before := h2.Estimate()
	h2.Add([]byte("element-1"))
	if h2.Estimate() != before {
		t.Error("seed se nije ispravno ucitao")
	}
}

func TestDeserializeCorrupted(t *testing.T) {
	h, _ := New(8)
	data := h.Serialize()

	if _, err := Deserialize(nil); err == nil {
		t.Error("prazni podaci treba da daju gresku")
	}
	if _, err := Deserialize(data[:len(data)-1]); err == nil {
		t.Error("skraceni podaci treba da daju gresku")
	}
	bad := append([]byte(nil), data...)
	bad[0] = 99 // nevalidno p
	if _, err := Deserialize(bad); err == nil {
		t.Error("nevalidno p treba da da gresku")
	}
	bad = append([]byte(nil), data...)
	bad[10] = 200 // nemoguca vrednost registra
	if _, err := Deserialize(bad); err == nil {
		t.Error("nemoguca vrednost registra treba da da gresku")
	}
}

func TestMerge(t *testing.T) {
	a, _ := New(12)
	b, _ := Deserialize(a.Serialize()) // isti p i seed

	for i := 0; i < 5000; i++ {
		a.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	for i := 5000; i < 10000; i++ {
		b.Add([]byte(fmt.Sprintf("element-%d", i)))
	}
	if err := a.Merge(b); err != nil {
		t.Fatal(err)
	}
	if got := a.Estimate(); !within(got, 10000, 0.10) {
		t.Errorf("posle merge-a procena %v predaleko od 10000", got)
	}
}

func TestMergeIncompatible(t *testing.T) {
	a, _ := New(10)
	b, _ := New(12) // drugo p
	if err := a.Merge(b); err == nil {
		t.Error("razlicito p treba da da gresku")
	}
}
