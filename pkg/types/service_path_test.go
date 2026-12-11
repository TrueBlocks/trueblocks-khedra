package types

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIpfsServicePathValidation(t *testing.T) {
	withConfig := t.TempDir()
	if err := os.WriteFile(filepath.Join(withConfig, "config"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	withoutConfig := t.TempDir()

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"no path", "", false},
		{"path with an IPFS config", withConfig, false},
		{"path without an IPFS config", withoutConfig, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := Service{Name: "ipfs", Enabled: true, Port: 5001, Path: tt.path}
			err := svc.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestWriteToFileIpfsPath(t *testing.T) {
	for _, path := range []string{"", "/mnt/md0/ipfs-data"} {
		cfg := NewConfig()
		ipfs := cfg.Services["ipfs"]
		ipfs.Path = path
		cfg.Services["ipfs"] = ipfs

		fn := filepath.Join(t.TempDir(), "config.yaml")
		if err := cfg.WriteToFile(fn); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(fn)
		if err != nil {
			t.Fatal(err)
		}
		has := strings.Contains(string(b), "path: ")
		if want := path != ""; has != want {
			t.Errorf("path %q: written file has a path line = %v, want %v", path, has, want)
		}
		if path != "" && !strings.Contains(string(b), `path: "`+path+`"`) {
			t.Errorf("written file does not carry path %q", path)
		}
	}
}
