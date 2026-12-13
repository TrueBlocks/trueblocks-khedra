package app

import (
	"os"
	"strings"
	"testing"
)

func TestParseStopAt(t *testing.T) {
	tests := []struct {
		spec    string
		chain   string
		block   uint64
		wantErr string
	}{
		{"mainnet:2269848", "mainnet", 2269848, ""},
		{"gnosis:1", "gnosis", 1, ""},
		{"mainnet", "", 0, "takes <chain>:<block>"},
		{":2269848", "", 0, "takes <chain>:<block>"},
		{"mainnet:abc", "", 0, "not a block number"},
		{"mainnet:0", "", 0, "not a block number"},
		{"mainnet:", "", 0, "not a block number"},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			chain, block, err := parseStopAt(tt.spec)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || chain != tt.chain || block != tt.block {
				t.Errorf("parseStopAt(%q) = %q, %d, %v", tt.spec, chain, block, err)
			}
		})
	}
}

func TestDaemonStopAtArgs(t *testing.T) {
	saved := os.Args
	defer func() { os.Args = saved }()

	os.Args = []string{"khedra", "daemon", "--stop-at", "mainnet:2269848"}
	if u := getUnknownCmd(); u != "" {
		t.Errorf("unknown = %q, want none", u)
	}
	if err := validateArgs(1, 3); err != nil {
		t.Errorf("validateArgs: %v", err)
	}

	os.Args = []string{"khedra", "daemon", "mainnet:2269848"}
	if u := getUnknownCmd(); u != "mainnet:2269848" {
		t.Errorf("a bare value: unknown = %q", u)
	}

	os.Args = []string{"khedra", "daemon"}
	if err := validateArgs(1, 1); err != nil {
		t.Errorf("plain daemon: %v", err)
	}
}

func TestCountFlagValues(t *testing.T) {
	takes := map[string]bool{"--stop-at": true, "--chain": true}
	if n := countFlagValues([]string{"daemon", "--stop-at", "mainnet:1"}, takes); n != 1 {
		t.Errorf("n = %d", n)
	}
	if n := countFlagValues([]string{"rescrape", "--chain", "gnosis", "1,2"}, takes); n != 1 {
		t.Errorf("n = %d", n)
	}
	if n := countFlagValues([]string{"daemon"}, takes); n != 0 {
		t.Errorf("n = %d", n)
	}
}
