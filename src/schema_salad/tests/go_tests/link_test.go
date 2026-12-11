package salad

import (
	"net/http"
	"net/http/httptest"
	"os"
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
	if httpClient.Timeout <= 0 {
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
	previous := httpClient.Timeout
	httpClient.Timeout = 100 * time.Millisecond
	defer func() { httpClient.Timeout = previous }()
	_, err := LoadDocumentBytes([]byte("target: "+server.URL+"/stalled\n"), "link.yml")
	if err == nil || !strings.Contains(err.Error(), "contains undefined reference") {
		t.Fatalf("unexpected error %v", err)
	}
}
