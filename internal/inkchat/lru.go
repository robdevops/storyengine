package inkchat

import (
	"container/list"
	"crypto/sha256"
)

// cacheSize is how many host states the engine keeps in memory: a fixed
// engineering limit (plan2 §6). The engine keeps no per-play state and
// cannot know how many plays are active, so it is not sized by them.
const cacheSize = 256

// lru keeps host states by the hash of their path. An entry is never
// advanced: a Step clones it (under the engine's mutex) and advances the
// clone, so no Clone ever runs while its source changes (the ink
// runtime's contract). It is not safe for concurrent use on its own: the
// engine's mutex guards it.
type lru struct {
	size  int
	order *list.List // front: most recently used
	at    map[[sha256.Size]byte]*list.Element
}

type lruEntry struct {
	key [sha256.Size]byte
	m   *machine
}

func newLRU(size int) *lru {
	return &lru{size: size, order: list.New(), at: map[[sha256.Size]byte]*list.Element{}}
}

// get returns the state kept under key, or nil. The caller must clone it
// before changing anything.
func (c *lru) get(key [sha256.Size]byte) *machine {
	el := c.at[key]
	if el == nil {
		return nil
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruEntry).m
}

// put keeps m under key, dropping the least recently used entry when
// full. m must not be changed afterwards.
func (c *lru) put(key [sha256.Size]byte, m *machine) {
	if c.size <= 0 {
		return
	}
	if el := c.at[key]; el != nil {
		el.Value.(*lruEntry).m = m
		c.order.MoveToFront(el)
		return
	}
	c.at[key] = c.order.PushFront(&lruEntry{key: key, m: m})
	for c.order.Len() > c.size {
		last := c.order.Back()
		c.order.Remove(last)
		delete(c.at, last.Value.(*lruEntry).key)
	}
}

// resize sets the most entries kept, 0 to keep none, dropping all.
func (c *lru) resize(size int) {
	c.size = size
	c.order.Init()
	clear(c.at)
}

// len is how many entries are kept.
func (c *lru) len() int { return c.order.Len() }
