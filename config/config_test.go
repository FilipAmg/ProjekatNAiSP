package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("default mora biti validan: %v", err)
	}
}

func TestParsePartialKeepsDefaults(t *testing.T) {
	cfg, err := Parse([]byte(`{"block_size_kb": 8, "memtable_type": "skiplist"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BlockSizeKB != 8 || cfg.MemtableType != "skiplist" {
		t.Error("vrednosti iz fajla nisu primenjene")
	}
	def := Default()
	if cfg.CacheSize != def.CacheSize || cfg.LSMMaxLevels != def.LSMMaxLevels {
		t.Error("nedostajuca polja treba da ostanu default")
	}
}

func TestParseEmptyObject(t *testing.T) {
	cfg, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != Default() {
		t.Error("prazan JSON treba da da default")
	}
}

func TestParseInvalid(t *testing.T) {
	cases := map[string]string{
		"los blok":        `{"block_size_kb": 5}`,
		"los memtable":    `{"memtable_type": "lista"}`,
		"los algoritam":   `{"compaction_algorithm": "xyz"}`,
		"negativan cache": `{"cache_size": -1}`,
		"fpr van opsega":  `{"bloom_false_positive": 1.5}`,
		"nepoznato polje": `{"block_sizee_kb": 8}`,
		"pokvaren json":   `{"block_size_kb": `,
		"pogresan tip":    `{"block_size_kb": "osam"}`,
	}
	for name, js := range cases {
		if _, err := Parse([]byte(js)); err == nil {
			t.Errorf("%s: treba da vrati gresku", name)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != Default() {
		t.Error("fajl koji ne postoji treba da da default")
	}
}

func TestLoadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"block_size_kb": 16}`), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BlockSizeKB != 16 {
		t.Errorf("ocekivano 16, dobijeno %d", cfg.BlockSizeKB)
	}
}
