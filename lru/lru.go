package lru

import (
	"container/list"
	"errors"
	"sync"
)

var ErrInvalidCapacity = errors.New("lru:kapacitet mora biti >0")

type entry[K comparable, V any] struct {
	key   K
	value V
}
type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	order    *list.List //najskorije koriscen
	items    map[K]*list.Element
}

func New[K comparable, V any](capacity int) (*Cache[K, V], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	return &Cache[K, V]{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[K]*list.Element, capacity),
	}, nil
}

// Get vraca vrednost i oznaca je kao najskorije koricenu
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(*entry[K, V]).value, true
	}
	var zero V
	return zero, false
}

// Put dodaje ili menja vrednost,Ako je kes pun,izbacuje najstariji element
func (c *Cache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		el.Value.(*entry[K, V]).value = value
		c.order.MoveToFront(el)
		return
	}
	if c.order.Len() >= c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry[K, V]).key)
	}
	c.items[key] = c.order.PushFront(&entry[K, V]{key: key, value: value})
}

// Update menja vrednost samo ako kljuc vec postoji (ne dodaje novi element).
// Vraca true ako je kljuc bio u kesu.
func (c *Cache[K, V]) Update(key K, value V) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[key]
	if !ok {
		return false
	}
	el.Value.(*entry[K, V]).value = value
	c.order.MoveToFront(el)
	return true
}

// Delete uklanja kljuc iz kesa (npr. pri DELETE operaciji).
func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.order.Remove(el)
		delete(c.items, key)
	}
}

func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}
