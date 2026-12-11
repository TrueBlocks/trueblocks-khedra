package install

import (
	"os"
	"path/filepath"
	"testing"
)

const unreachableConfig = `general:
  dataFolder: "/tmp"
  strategy: "scratch"
  detail: "index"
chains:
  mainnet:
    name: "mainnet"
    rpcs:
      - "http://127.0.0.1:1"
    enabled: true
    chainId: 1
`

// A config whose mainnet RPC does not answer (a tunnel not up yet at boot) is
// still a config: the daemon must use it, never fall back to the defaults.
func TestConfiguredWithUnreachableRpc(t *testing.T) {
	fn := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(fn, []byte(unreachableConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KHEDRA_TEST_CONFIG_FN", fn)

	if !Configured() {
		t.Error("Configured() = false for a valid config with an unreachable RPC, want true")
	}
	if ConfiguredAndReachable() {
		t.Error("ConfiguredAndReachable() = true with an unreachable RPC, want false")
	}
}

func TestConfiguredWithoutConfig(t *testing.T) {
	t.Setenv("KHEDRA_TEST_CONFIG_FN", filepath.Join(t.TempDir(), "missing.yaml"))
	if Configured() {
		t.Error("Configured() = true with no config file, want false")
	}
}
