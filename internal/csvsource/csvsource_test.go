package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCSVAcceptsUTF8BOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "contributions.csv")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbfdate,count\n2024-01-01,3\n"), 0600); err != nil {
		t.Fatalf("failed to write CSV input: %v", err)
	}

	counts, err := LoadCSV(path)
	if err != nil {
		t.Fatalf("LoadCSV() error = %v", err)
	}
	if len(counts) != 1 {
		t.Fatalf("LoadCSV() returned %d dates, want 1", len(counts))
	}
	for _, count := range counts {
		if count != 3 {
			t.Fatalf("contribution count = %d, want 3", count)
		}
	}
}
