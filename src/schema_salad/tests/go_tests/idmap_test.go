package salad

import (
	"reflect"
	"strings"
	"testing"
)

func load(t *testing.T, document string) *Registry {
	loaded, err := LoadDocumentBytes([]byte(document), "registry.yml")
	if err != nil {
		t.Fatal(err)
	}
	return loaded.(*Registry)
}

func TestMapForm(t *testing.T) {
	list := load(t, "entries:\n  - {name: b, value: '1'}\n  - {name: a, value: '2'}\n")
	for _, form := range []string{"entries:\n  b: '1'\n  a: '2'\n", "entries:\n  b: {value: '1'}\n  a: {value: '2'}\n"} {
		if mapped := load(t, form); !reflect.DeepEqual(mapped, list) {
			t.Errorf("expected %+v, got %+v", list.Entries, mapped.Entries)
		}
	}
}

func TestMissingMapPredicate(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("entries: []\nstrict:\n  a: '1'\n"), "bad.yml")
	if err == nil || !strings.Contains(err.Error(), "No mapPredicate") {
		t.Fatalf("unexpected error %v", err)
	}
}
