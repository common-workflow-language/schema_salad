package salad

import (
	"os"
	"strings"
	"testing"
)

type offlineFetcher struct{ *DefaultFetcher }

func (f offlineFetcher) CheckExists(uri string) bool {
	return strings.HasPrefix(uri, "http") || f.DefaultFetcher.CheckExists(uri)
}

func TestMetaschema(t *testing.T) {
	data, err := os.ReadFile("metaschema.yml")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadDocumentWithFetcher(data, "metaschema.yml", offlineFetcher{NewDefaultFetcher()})
	if err != nil {
		t.Fatal(err)
	}
	if entries := loaded.([]any); len(entries) != 24 {
		t.Fatalf("expected 24 entries, got %d", len(entries))
	}
}
