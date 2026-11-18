package lru

import "testing"

func TestInvalidCapacity(t *testing.T) {
	for _, c := range []int{0, -1} {
		if _, err := New[string, int](c); err == nil {
			t.Errorf("New(%d) treba da vrati gresku", c)
		}
	}
}

func TestPutGet(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf("ocekivano 1, dobijeno %d (%v)", v, ok)
	}
	if _, ok := c.Get("b"); ok {
		t.Error("b ne postoji")
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3) // izbacuje a
	if _, ok := c.Get("a"); ok {
		t.Error("a treba da bude izbacen")
	}
	if _, ok := c.Get("b"); !ok {
		t.Error("b treba da postoji")
	}
	if c.Len() != 2 {
		t.Errorf("ocekivano 2, dobijeno %d", c.Len())
	}
}

func TestGetRefreshesOrder(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // a je sada najskoriji, b je najstariji
	c.Put("c", 3) // izbacuje b
	if _, ok := c.Get("b"); ok {
		t.Error("b treba da bude izbacen")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("a treba da postoji")
	}
}

func TestPutExistingUpdatesValue(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	c.Put("a", 10)
	if v, _ := c.Get("a"); v != 10 {
		t.Errorf("ocekivano 10, dobijeno %d", v)
	}
	if c.Len() != 1 {
		t.Errorf("ocekivano 1 element, dobijeno %d", c.Len())
	}
}

func TestUpdateOnlyIfPresent(t *testing.T) {
	c, _ := New[string, int](2)
	if c.Update("a", 1) {
		t.Error("Update ne sme da doda novi kljuc")
	}
	if c.Len() != 0 {
		t.Error("kes treba da bude prazan")
	}
	c.Put("a", 1)
	if !c.Update("a", 2) {
		t.Error("Update treba da vrati true za postojeci kljuc")
	}
	if v, _ := c.Get("a"); v != 2 {
		t.Errorf("ocekivano 2, dobijeno %d", v)
	}
}

func TestDelete(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	c.Delete("a")
	c.Delete("nepostojeci") // ne sme da pukne
	if _, ok := c.Get("a"); ok {
		t.Error("a treba da bude obrisan")
	}
	if c.Len() != 0 {
		t.Errorf("ocekivano 0, dobijeno %d", c.Len())
	}
}

func TestStructKey(t *testing.T) {
	type blockKey struct {
		path string
		n    int
	}
	c, _ := New[blockKey, []byte](2)
	c.Put(blockKey{"data/1.db", 0}, []byte("blok"))
	if v, ok := c.Get(blockKey{"data/1.db", 0}); !ok || string(v) != "blok" {
		t.Error("kljuc tipa struct ne radi")
	}
}
