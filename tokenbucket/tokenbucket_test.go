package tokenbucket

import (
	"testing"
	"time"
)

// newFake pravi bucket ciji se sat kontrolise iz testa.
func newFake(t *testing.T, max uint32, interval time.Duration) (*TokenBucket, *time.Time) {
	t.Helper()
	tb, err := New(max, interval)
	if err != nil {
		t.Fatal(err)
	}
	clock := time.Unix(1000, 0)
	tb.lastReset = clock
	tb.now = func() time.Time { return clock }
	return tb, &clock
}

func TestInvalidParams(t *testing.T) {
	if _, err := New(0, time.Second); err == nil {
		t.Error("0 tokena treba da vrati gresku")
	}
	if _, err := New(5, 0); err == nil {
		t.Error("interval 0 treba da vrati gresku")
	}
	if _, err := New(5, -time.Second); err == nil {
		t.Error("negativan interval treba da vrati gresku")
	}
}

func TestAllowUntilEmpty(t *testing.T) {
	tb, _ := newFake(t, 3, time.Minute)
	for i := 0; i < 3; i++ {
		if !tb.Allow() {
			t.Fatalf("zahtev %d treba da prodje", i+1)
		}
	}
	if tb.Allow() {
		t.Error("cetvrti zahtev treba da bude odbijen")
	}
}

func TestRefillAfterInterval(t *testing.T) {
	tb, clock := newFake(t, 2, time.Minute)
	tb.Allow()
	tb.Allow()
	if tb.Allow() {
		t.Fatal("bucket treba da bude prazan")
	}

	*clock = clock.Add(59 * time.Second)
	if tb.Allow() {
		t.Error("interval jos nije istekao")
	}

	*clock = clock.Add(2 * time.Second)
	if !tb.Allow() {
		t.Error("posle intervala bucket treba da se napuni")
	}
	if tb.Tokens() != 1 {
		t.Errorf("ocekivano 1 preostalih, dobijeno %d", tb.Tokens())
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	tb, _ := newFake(t, 5, time.Minute)
	tb.Allow()
	tb.Allow()

	tb2, err := Deserialize(tb.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	if tb2.maxTokens != 5 || tb2.tokens != 3 || tb2.interval != time.Minute {
		t.Errorf("stanje se razlikuje: %d/%d, %v", tb2.tokens, tb2.maxTokens, tb2.interval)
	}
	if !tb2.lastReset.Equal(tb.lastReset) {
		t.Error("lastReset se razlikuje")
	}
}

func TestDeserializeCorrupted(t *testing.T) {
	tb, _ := newFake(t, 5, time.Minute)
	data := tb.Serialize()

	if _, err := Deserialize(nil); err == nil {
		t.Error("prazni podaci treba da daju gresku")
	}
	if _, err := Deserialize(data[:23]); err == nil {
		t.Error("skraceni podaci treba da daju gresku")
	}
	bad := append([]byte(nil), data...)
	bad[7] = 99 // tokens > maxTokens
	if _, err := Deserialize(bad); err == nil {
		t.Error("tokens > max treba da da gresku")
	}
}
