package app

import (
	"testing"

	"github.com/TrueBlocks/trueblocks-khedra/v6/pkg/types"
)

func TestScraperInitMode(t *testing.T) {
	tests := []struct {
		strategy string
		detail   string
		want     string
	}{
		{"scratch", "index", "none"},
		{"scratch", "bloom", "none"},
		{"download", "bloom", "blooms"},
		{"download", "index", "all"},
	}
	for _, tt := range tests {
		got := scraperInitMode(types.General{Strategy: tt.strategy, Detail: tt.detail})
		if got != tt.want {
			t.Errorf("scraperInitMode(%q, %q) = %q, want %q", tt.strategy, tt.detail, got, tt.want)
		}
	}
}
