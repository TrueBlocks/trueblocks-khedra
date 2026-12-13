package app

import (
	"os"
	"strings"
	"testing"
)

func TestParseStopAt(t *testing.T) {
	tests := []struct {
		spec    string
		want    map[string]uint64
		wantErr string
	}{
		{"mainnet:2269848", map[string]uint64{"mainnet": 2269848}, ""},
		{"mainnet:2269848,gnosis:16214414", map[string]uint64{"mainnet": 2269848, "gnosis": 16214414}, ""},
		{"mainnet", nil, "takes <chain>:<block>"},
		{":2269848", nil, "takes <chain>:<block>"},
		{"mainnet:2269848,", nil, "takes <chain>:<block>"},
		{"mainnet:abc", nil, "not a block number"},
		{"mainnet:0", nil, "not a block number"},
		{"mainnet:", nil, "not a block number"},
		{"mainnet:1,mainnet:2", nil, "more than once"},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			got, err := parseStopAt(tt.spec)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for chain, block := range tt.want {
				if got[chain] != block {
					t.Errorf("%s = %d, want %d", chain, got[chain], block)
				}
			}
		})
	}
}

func TestDaemonStopAtArgs(t *testing.T) {
	saved := os.Args
	defer func() { os.Args = saved }()

	os.Args = []string{"khedra", "daemon", "--stop-at", "mainnet:2269848,gnosis:16214414"}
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
