package cms

import (
	"fmt"
	"testing"
)

func TestAddEstimate(t *testing.T) {
	c, err := New(0.01, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		c.Add([]byte("jabuka"))
	}
	for i := 0; i < 2; i++ {
		c.Add([]byte("kruska"))
	}
	if got := c.Estimate([]byte("jabuka")); got != 5 {
		t.Errorf("jabuka: ocekivano 5, dobijeno %d", got)
	}
	if got := c.Estimate([]byte("kruska")); got != 2 {
		t.Errorf("kruska: ocekivano 2, dobijeno %d", got)
	}
	if got := c.Estimate([]byte("sljiva")); got != 0 {
		t.Errorf("sljiva: ocekivano 0, dobijeno %d", got)
	}
}

// CMS nikad ne sme da potceni
func TestNeverUnderestimates(t *testing.T) {
	c, _ := New(0.01, 0.01)
	for i := 0; i < 500; i++ {
		key := []byte(fmt.Sprintf("key-%d", i))
		for j := 0; j <= i%7; j++ {
			c.Add(key)
		}
	}
	for i := 0; i < 500; i++ {
		key := []byte(fmt.Sprintf("key-%d", i))
		real := uint32(i%7 + 1)
		if got := c.Estimate(key); got < real {
			t.Fatalf("key-%d: procena %d manja od stvarne %d", i, got, real)
		}
	}
}

func TestInvalidParams(t *testing.T) {
	cases := [][2]float64{{0, 0.01}, {0.01, 0}, {1, 0.01}, {0.01, 1}, {-1, 0.01}, {0.01, 2}}
	for _, c := range cases {
		if _, err := New(c[0], c[1]); err == nil {
			t.Errorf("New(%v, %v) treba da vrati gresku", c[0], c[1])
		}
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	c, _ := New(0.01, 0.01)
	for i := 0; i < 5; i++ {
		c.Add([]byte("jabuka"))
	}
	c2, err := Deserialize(c.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if c2.M() != c.M() || c2.K() != c.K() {
		t.Fatal("m ili k se razlikuju")
	}
	if got := c2.Estimate([]byte("jabuka")); got != 5 {
		t.Errorf("ocekivano 5, dobijeno %d", got)
	}
}

func TestDeserializeCorrupted(t *testing.T) {
	c, _ := New(0.1, 0.1)
	data := c.Serialize()

	if _, err := Deserialize(nil); err == nil {
		t.Error("prazni podaci treba da daju gresku")
	}
	if _, err := Deserialize(data[:len(data)-1]); err == nil {
		t.Error("skraceni podaci treba da daju gresku")
	}
	bad := append([]byte(nil), data...)
	for i := 0; i < 8; i++ {
		bad[i] = 0xFF // ogroman m
	}
	if _, err := Deserialize(bad); err == nil {
		t.Error("ogroman m treba da da gresku")
	}
}

func TestMerge(t *testing.T) {
	a, _ := New(0.01, 0.01)
	b, _ := Deserialize(a.Serialize()) // iste hash funkcije

	for i := 0; i < 3; i++ {
		a.Add([]byte("jabuka"))
	}
	for i := 0; i < 4; i++ {
		b.Add([]byte("jabuka"))
	}
	b.Add([]byte("kruska"))

	if err := a.Merge(b); err != nil {
		t.Fatal(err)
	}
	if got := a.Estimate([]byte("jabuka")); got != 7 {
		t.Errorf("jabuka: ocekivano 7, dobijeno %d", got)
	}
	if got := a.Estimate([]byte("kruska")); got != 1 {
		t.Errorf("kruska: ocekivano 1, dobijeno %d", got)
	}
}

func TestMergeIncompatible(t *testing.T) {
	a, _ := New(0.01, 0.01)
	b, _ := New(0.001, 0.01) // drugi m
	if err := a.Merge(b); err == nil {
		t.Error("razliciti m treba da daju gresku")
	}
}
