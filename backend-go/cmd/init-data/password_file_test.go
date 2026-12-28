package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadPasswordFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "password")
	if _, err := readPasswordFile(path); err == nil {
		t.Fatal("missing file accepted")
	}
	for _, tc := range []struct{ in, want string }{
		{"", ""}, {"\r\n", ""}, {"a\nb", ""}, {"text\n\n", ""},
		{" text \r\n", " text "}, {"text\n", "text"}, {"text", "text"},
	} {
		if err := os.WriteFile(path, []byte(tc.in), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readPasswordFile(path)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("unexpected result for %q: %v", tc.in, err)
		}
	}
}
