package salad

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestLinkCheckedOnce(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requests++
	}))
	defer server.Close()
	document := []byte("target: " + server.URL + "/there\n")
	for range 2 {
		if _, err := LoadDocumentBytes(document, "link.yml"); err != nil {
			t.Fatal(err)
		}
	}
	if requests != 1 {
		t.Fatalf("expected one request, got %d", requests)
	}
}

func TestDefaultTimeout(t *testing.T) {
	if NewDefaultFetcher().Client.Timeout <= 0 {
		t.Fatal("expected HTTP requests to time out")
	}
}

func TestStalledServer(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)
	fetcher := NewDefaultFetcher()
	fetcher.Client.Timeout = 100 * time.Millisecond
	_, err := LoadDocumentWithFetcher([]byte("target: "+server.URL+"/stalled\n"), "link.yml", fetcher)
	if err == nil || !strings.Contains(err.Error(), "contains undefined reference") {
		t.Fatalf("unexpected error %v", err)
	}
}

type memoryFetcher map[string]string

func (m memoryFetcher) FetchText(uri string) ([]byte, error) {
	return []byte(m[path.Base(uri)]), nil
}

func (m memoryFetcher) CheckExists(uri string) bool {
	_, found := m[path.Base(uri)]
	return found
}

func TestSuppliedFetcher(t *testing.T) {
	fetcher := memoryFetcher{"name.txt": "https://example.invalid/known", "known": ""}
	_, err := LoadDocumentWithFetcher([]byte("target: {$include: name.txt}\n"), "link.yml", fetcher)
	if err != nil {
		t.Fatal(err)
	}
}
