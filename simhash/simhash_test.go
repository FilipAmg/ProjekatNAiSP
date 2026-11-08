package simhash

import "testing"

const base = "the quick brown fox jumps over the lazy dog while the sun sets slowly behind the distant mountains and the birds return to their nests"
const similar = "the quick brown fox jumps over the lazy dog while the sun sets slowly behind the distant hills and the birds return to their nests"
const different = "database engines store key value pairs on disk using log structured merge trees with bloom filters and sorted string tables for fast lookups"

func TestDeterministic(t *testing.T) {
	if Fingerprint(base) != Fingerprint(base) {
		t.Error("isti tekst mora da da isti fingerprint")
	}
}

func TestCaseAndPunctuationIgnored(t *testing.T) {
	if Fingerprint("Hello, World!") != Fingerprint("hello world") {
		t.Error("velika slova i interpunkcija ne smeju da uticu")
	}
}

func TestIdenticalDistanceZero(t *testing.T) {
	fp := Fingerprint(base)
	if d := Distance(fp, fp); d != 0 {
		t.Errorf("ocekivano 0, dobijeno %d", d)
	}
}

func TestSimilarCloserThanDifferent(t *testing.T) {
	a := Fingerprint(base)
	dSimilar := Distance(a, Fingerprint(similar))
	dDifferent := Distance(a, Fingerprint(different))
	t.Logf("slican: %d, razlicit: %d", dSimilar, dDifferent)
	if dSimilar >= dDifferent {
		t.Errorf("slican tekst (%d) treba da bude blizi od razlicitog (%d)", dSimilar, dDifferent)
	}
}

func TestDistanceKnownValues(t *testing.T) {
	if d := Distance(0b1010, 0b0110); d != 2 {
		t.Errorf("ocekivano 2, dobijeno %d", d)
	}
	if d := Distance(0, ^uint64(0)); d != 64 {
		t.Errorf("ocekivano 64, dobijeno %d", d)
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	fp := Fingerprint(base)
	got, err := Deserialize(Serialize(fp))
	if err != nil {
		t.Fatal(err)
	}
	if got != fp {
		t.Errorf("ocekivano %d, dobijeno %d", fp, got)
	}
}

func TestDeserializeCorrupted(t *testing.T) {
	if _, err := Deserialize(nil); err == nil {
		t.Error("prazni podaci treba da daju gresku")
	}
	if _, err := Deserialize(make([]byte, 7)); err == nil {
		t.Error("kratki podaci treba da daju gresku")
	}
}
