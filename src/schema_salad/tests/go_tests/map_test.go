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

func TestNestedLists(t *testing.T) {
	const document = "scores: {}\nlabels: {}\n"
	loaded, err := LoadDocumentBytes([]byte(document+"flat: {a: [1, [2]]}\n"), "map.yml")
	if err != nil {
		t.Fatal(err)
	}
	if flat := loaded.(*Table).Flat["a"]; len(flat) != 2 {
		t.Errorf("expected flattened list, got %v", flat)
	}
	if _, err := LoadDocumentBytes([]byte(document+"kept: {a: [1, [2]]}\n"), "map.yml"); err == nil {
		t.Error("expected nested list to be kept")
	}
}

func TestNestedListsOfRecord(t *testing.T) {
	document := "scores: {}\nlabels: {}\nfixed: {numbers: [1, [2]]}\n"
	if _, err := LoadDocumentBytes([]byte(document), "map.yml"); err == nil {
		t.Error("expected nested list to be kept")
	}
}
