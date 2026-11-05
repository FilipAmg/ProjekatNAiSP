package bloomfilter

import (
	"fmt"
	"testing"
)

func TestAddContains(t *testing.T) {
	bf, err := New(1000, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1000; i++ {
		bf.Add([]byte(fmt.Sprintf("key-%d", i)))
	}
	// nema lazno negativnih
	for i := 0; i < 1000; i++ {
		if !bf.Contains([]byte(fmt.Sprintf("key-%d", i))) {
			t.Fatalf("key-%d treba da postoji", i)
		}
	}
	// lazno pozitivni oko 1%, dozvoljavamo do 3%
	fp := 0
	for i := 0; i < 10000; i++ {
		if bf.Contains([]byte(fmt.Sprintf("other-%d", i))) {
			fp++
		}
	}
	if fp > 300 {
		t.Fatalf("previse lazno pozitivnih: %d/10000", fp)
	}
}

func TestInvalidParams(t *testing.T) {
	cases := []struct {
		n int
		p float64
	}{{0, 0.01}, {-5, 0.01}, {100, 0}, {100, 1}, {100, 1.5}, {100, -0.1}}
	for _, c := range cases {
		if _, err := New(c.n, c.p); err == nil {
			t.Errorf("New(%d, %v) treba da vrati gresku", c.n, c.p)
		}
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	bf, _ := New(1000, 0.01)
	bf.Add([]byte("jabuka"))
	bf.Add([]byte("kruska"))

	bf2, err := Deserialize(bf.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if bf2.M() != bf.M() || bf2.K() != bf.K() {
		t.Fatal("m ili k se razlikuju")
	}
	if !bf2.Contains([]byte("jabuka")) || !bf2.Contains([]byte("kruska")) {
		t.Fatal("elementi nedostaju nakon deserijalizacije")
	}
}

func TestDeserializeCorrupted(t *testing.T) {
	bf, _ := New(100, 0.01)
	data := bf.Serialize()

	if _, err := Deserialize(nil); err == nil {
		t.Error("prazni podaci treba da daju gresku")
	}
	if _, err := Deserialize(data[:len(data)-1]); err == nil {
		t.Error("skraceni podaci treba da daju gresku")
	}
	bad := append([]byte(nil), data...)
	for i := 8; i < 12; i++ {
		bad[i] = 0xFF // ogroman k
	}
	if _, err := Deserialize(bad); err == nil {
		t.Error("ogroman k treba da da gresku")
	}
}

func TestMerge(t *testing.T) {
	a, _ := New(1000, 0.01)
	// b ima iste parametre i seed-ove kao a
	b, _ := Deserialize(a.Serialize())

	a.Add([]byte("jabuka"))
	b.Add([]byte("kruska"))

	if err := a.Merge(b); err != nil {
		t.Fatal(err)
	}
	if !a.Contains([]byte("jabuka")) || !a.Contains([]byte("kruska")) {
		t.Fatal("merge treba da sadrzi oba elementa")
	}
}

func TestMergeIncompatible(t *testing.T) {
	a, _ := New(1000, 0.01)
	b, _ := New(2000, 0.01) // drugi m
	if err := a.Merge(b); err == nil {
		t.Error("razliciti m treba da daju gresku")
	}
}
