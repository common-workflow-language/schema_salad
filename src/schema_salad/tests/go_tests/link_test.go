package salad

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolvedLink(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "there.yml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(directory, "link.yml")
	loaded, err := LoadDocumentBytes([]byte("target: there.yml\nothers: [a, '#b']\n"), file)
	if err != nil {
		t.Fatal(err)
	}
	link := loaded.(*Link)
	base := "file://" + filepath.ToSlash(directory)
	if link.Target != base+"/there.yml" || link.Others[0] != base+"/link.yml#/a" || link.Others[1] != base+"/link.yml#b" {
		t.Fatalf("unexpected link %+v", link)
	}
	_, err = LoadDocumentBytes([]byte("target: gone.yml\n"), file)
	if err == nil || !strings.Contains(err.Error(), "contains undefined reference to `"+base+"/gone.yml`") {
		t.Fatalf("unexpected error %v", err)
	}
}
