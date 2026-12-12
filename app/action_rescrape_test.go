package app

import (
	"reflect"
	"testing"
)

func TestRescrapeBlocks(t *testing.T) {
	got := rescrapeBlocks("12688030,12750001,13000001")
	want := []string{"12688030", "12750001", "13000001"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rescrapeBlocks() = %v, want %v", got, want)
	}
}

func TestRescrapeCommand(t *testing.T) {
	cmds, flags := extractCmdsAndFlags()
	if !cmds["rescrape"] {
		t.Error("khedra has no rescrape command")
	}
	if !flags["--chain"] {
		t.Error("the rescrape command has no --chain flag")
	}
}
