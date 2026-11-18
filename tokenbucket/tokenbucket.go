package tokenbucket

import (
	"encoding/binary"
	"errors"
	"sync"
	"time"
)

var (
	ErrInvalidParams = errors.New("tokenbucket: broj tokena i interval moraju biti > 0")
	ErrCorrupted     = errors.New("tokenbucket: neispravni podaci")
)

type TokenBucket struct {
	mu        sync.Mutex
	maxTokens uint32
	tokens    uint32
	interval  time.Duration
	lastReset time.Time
	now       func() time.Time
}

func New(maxTokens uint32, interval time.Duration) (*TokenBucket, error) {
	if maxTokens == 0 || interval <= 0 {
		return nil, ErrInvalidParams
	}
	return &TokenBucket{
		maxTokens: maxTokens,
		tokens:    maxTokens,
		interval:  interval,
		lastReset: time.Now(),
		now:       time.Now,
	}, nil
}

// refill vraca bucket na maksimum ako je interval istekao (pozivati pod lock-om).
func (tb *TokenBucket) refill() {
	n := tb.now()
	if n.Sub(tb.lastReset) >= tb.interval {
		tb.tokens = tb.maxTokens
		tb.lastReset = n
	}
}

// Allow trosi jedan token. Vraca false ako tokena nema.
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()
	if tb.tokens == 0 {
		return false
	}
	tb.tokens--
	return true
}

// Tokens vraca broj preostalih tokena (nakon eventualnog resetovanja).
func (tb *TokenBucket) Tokens() uint32 {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.refill()
	return tb.tokens
}

// Format: maxTokens (4) | tokens (4) | interval ns (8) | lastReset unix ns (8)
func (tb *TokenBucket) Serialize() []byte {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	buf := make([]byte, 24)
	binary.BigEndian.PutUint32(buf[0:4], tb.maxTokens)
	binary.BigEndian.PutUint32(buf[4:8], tb.tokens)
	binary.BigEndian.PutUint64(buf[8:16], uint64(tb.interval))
	binary.BigEndian.PutUint64(buf[16:24], uint64(tb.lastReset.UnixNano()))
	return buf
}

func Deserialize(data []byte) (*TokenBucket, error) {
	if len(data) != 24 {
		return nil, ErrCorrupted
	}
	maxTokens := binary.BigEndian.Uint32(data[0:4])
	tokens := binary.BigEndian.Uint32(data[4:8])
	interval := time.Duration(binary.BigEndian.Uint64(data[8:16]))
	lastReset := time.Unix(0, int64(binary.BigEndian.Uint64(data[16:24])))

	if maxTokens == 0 || tokens > maxTokens || interval <= 0 {
		return nil, ErrCorrupted
	}
	return &TokenBucket{
		maxTokens: maxTokens,
		tokens:    tokens,
		interval:  interval,
		lastReset: lastReset,
		now:       time.Now,
	}, nil
}
