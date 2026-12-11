package salad

import (
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("scores: {a: 1}\nlabels: {b: c}\n"), "map.yml")
	if err != nil {
		t.Fatal(err)
	}
	table := loaded.(*Table)
	if table.Scores["a"] != 1 || table.Labels["b"] != "c" {
		t.Fatalf("unexpected table %v", table)
	}
}

func TestInvalidMapValue(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("scores: {a: x}\nlabels: {}\n"), "map.yml")
	if err == nil || !strings.Contains(err.Error(), "the `a` field is not valid") {
		t.Fatalf("unexpected error %v", err)
	}
}
