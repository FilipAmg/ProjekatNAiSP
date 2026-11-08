package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Config struct {
	DataDir string `json:"data_dir"`

	// Block manager i block cache (1.6)
	BlockSizeKB    int `json:"block_size_kb"`    // 4, 8 ili 16
	BlockCacheSize int `json:"block_cache_size"` // broj blokova u kesu

	// WAL (1.1)
	WALSegmentRecords int `json:"wal_segment_records"` // broj zapisa po segmentu
	WALSegmentBlocks  int `json:"wal_segment_blocks"`  // velicina segmenta u blokovima (1.1 DZ1)

	// Memtable (1.2)
	MemtableType        string `json:"memtable_type"`         // hashmap, skiplist, btree
	MemtableMaxElements int    `json:"memtable_max_elements"` // 0 = ne koristi se
	MemtableMaxSizeKB   int    `json:"memtable_max_size_kb"`  // 0 = ne koristi se
	MemtableInstances   int    `json:"memtable_instances"`    // N (1.2 DZ2)

	// Cache (1.5)
	CacheSize int `json:"cache_size"` // broj zapisa

	// SSTable (1.3)
	SummaryDegree      int     `json:"summary_degree"`       // svaki n-ti zapis iz Index-a ide u Summary
	BloomFalsePositive float64 `json:"bloom_false_positive"` // npr. 0.01
	BlobThresholdKB    int     `json:"blob_threshold_kb"`    // 2.8

	// LSM (1.4)
	LSMMaxLevels        int    `json:"lsm_max_levels"`
	CompactionAlgorithm string `json:"compaction_algorithm"` // size-tiered, leveled, hybrid
	SizeTieredMinTables int    `json:"size_tiered_min_tables"`
	LeveledLevel0Max    int    `json:"leveled_level0_max_tables"`
	LeveledSizeFactor   int    `json:"leveled_size_factor"`

	// Token bucket (2.2)
	TokenBucketTokens          int `json:"token_bucket_tokens"`
	TokenBucketIntervalSeconds int `json:"token_bucket_interval_seconds"`
}

func Default() Config {
	return Config{
		DataDir: "data",

		BlockSizeKB:    4,
		BlockCacheSize: 100,

		WALSegmentRecords: 100,
		WALSegmentBlocks:  16,

		MemtableType:        "hashmap",
		MemtableMaxElements: 1000,
		MemtableMaxSizeKB:   0,
		MemtableInstances:   1,

		CacheSize: 100,

		SummaryDegree:      5,
		BloomFalsePositive: 0.01,
		BlobThresholdKB:    64,

		LSMMaxLevels:        4,
		CompactionAlgorithm: "size-tiered",
		SizeTieredMinTables: 4,
		LeveledLevel0Max:    4,
		LeveledSizeFactor:   10,

		TokenBucketTokens:          100,
		TokenBucketIntervalSeconds: 60,
	}
}

// Validate proverava da li su sve vrednosti smislene.
func (c Config) Validate() error {
	var errs []error
	check := func(ok bool, format string, args ...any) {
		if !ok {
			errs = append(errs, fmt.Errorf(format, args...))
		}
	}

	check(c.DataDir != "", "data_dir ne sme biti prazan")
	check(c.BlockSizeKB == 4 || c.BlockSizeKB == 8 || c.BlockSizeKB == 16,
		"block_size_kb mora biti 4, 8 ili 16 (dobijeno %d)", c.BlockSizeKB)
	check(c.BlockCacheSize > 0, "block_cache_size mora biti > 0")

	check(c.WALSegmentRecords > 0, "wal_segment_records mora biti > 0")
	check(c.WALSegmentBlocks > 0, "wal_segment_blocks mora biti > 0")

	check(c.MemtableType == "hashmap" || c.MemtableType == "skiplist" || c.MemtableType == "btree",
		"memtable_type mora biti hashmap, skiplist ili btree (dobijeno %q)", c.MemtableType)
	check(c.MemtableMaxElements >= 0 && c.MemtableMaxSizeKB >= 0,
		"memtable_max_elements i memtable_max_size_kb ne smeju biti negativni")
	check(c.MemtableMaxElements > 0 || c.MemtableMaxSizeKB > 0,
		"mora biti zadat memtable_max_elements ili memtable_max_size_kb")
	check(c.MemtableInstances >= 1, "memtable_instances mora biti >= 1")

	check(c.CacheSize > 0, "cache_size mora biti > 0")

	check(c.SummaryDegree >= 1, "summary_degree mora biti >= 1")
	check(c.BloomFalsePositive > 0 && c.BloomFalsePositive < 1,
		"bloom_false_positive mora biti izmedju 0 i 1")
	check(c.BlobThresholdKB > 0, "blob_threshold_kb mora biti > 0")

	check(c.LSMMaxLevels >= 1, "lsm_max_levels mora biti >= 1")
	check(c.CompactionAlgorithm == "size-tiered" || c.CompactionAlgorithm == "leveled" || c.CompactionAlgorithm == "hybrid",
		"compaction_algorithm mora biti size-tiered, leveled ili hybrid (dobijeno %q)", c.CompactionAlgorithm)
	check(c.SizeTieredMinTables >= 2, "size_tiered_min_tables mora biti >= 2")
	check(c.LeveledLevel0Max >= 1, "leveled_level0_max_tables mora biti >= 1")
	check(c.LeveledSizeFactor >= 2, "leveled_size_factor mora biti >= 2")

	check(c.TokenBucketTokens > 0, "token_bucket_tokens mora biti > 0")
	check(c.TokenBucketIntervalSeconds > 0, "token_bucket_interval_seconds mora biti > 0")

	return errors.Join(errs...)
}

// Parse ucitava JSON preko default vrednosti i validira rezultat.
func Parse(data []byte) (Config, error) {
	cfg := Default()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // hvata greske u kucanju imena polja
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: neispravan JSON: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("config: neispravna podesavanja:\n%w", err)
	}
	return cfg, nil
}

// Load cita konfiguraciju iz fajla. Ako fajl ne postoji, vraca default vrednosti.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("config: ne mogu da procitam %s: %w", path, err)
	}
	return Parse(data)
}
