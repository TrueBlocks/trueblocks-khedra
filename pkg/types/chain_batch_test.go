package types

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func intPtr(n int) *int { return &n }

func TestChainBatchSizeValidation(t *testing.T) {
	tests := []struct {
		name      string
		batchSize *int
		wantErr   bool
	}{
		{"not set", nil, false},
		{"in range", intPtr(10000), false},
		{"too small", intPtr(49), true},
		{"too large", intPtr(10001), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := NewChain("gnosis", 100)
			ch.BatchSize = tt.batchSize
			err := ch.validate("gnosis")
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestChainBatchSizeRoundTrip(t *testing.T) {
	cfg := NewConfig()
	gnosis := NewChain("gnosis", 100)
	gnosis.BatchSize = intPtr(10000)
	cfg.Chains["gnosis"] = gnosis

	fn := filepath.Join(t.TempDir(), "config.yaml")
	if err := cfg.WriteToFile(fn); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(fn)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "    batchSize: 10000"); n != 1 {
		t.Errorf("written file has %d chain batchSize lines, want 1", n)
	}

	k := koanf.New(".")
	if err := k.Load(file.Provider(fn), yaml.Parser()); err != nil {
		t.Fatal(err)
	}
	var got Config
	if err := k.Unmarshal("", &got); err != nil {
		t.Fatal(err)
	}
	if bs := got.Chains["gnosis"].BatchSize; bs == nil || *bs != 10000 {
		t.Errorf("gnosis batchSize = %v, want 10000", bs)
	}
	if bs := got.Chains["mainnet"].BatchSize; bs != nil {
		t.Errorf("mainnet batchSize = %d, want not set", *bs)
	}
}

func TestChainBatchSizeFromEnv(t *testing.T) {
	t.Setenv("TB_KHEDRA_CHAINS_MAINNET_BATCHSIZE", "2000")
	cfg := NewConfig()
	if err := applyEnv(getEnvironmentKeys(cfg, InEnv), &cfg); err != nil {
		t.Fatal(err)
	}
	if bs := cfg.Chains["mainnet"].BatchSize; bs == nil || *bs != 2000 {
		t.Errorf("mainnet batchSize = %v, want 2000", bs)
	}
}
