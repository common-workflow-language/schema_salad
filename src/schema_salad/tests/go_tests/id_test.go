package salad

import (
	"strings"
	"testing"
)

const location = "http://example.com/wf.yml"

func load(t *testing.T, document string) *Workflow {
	loaded, err := LoadDocumentBytes([]byte(document), location)
	if err != nil {
		t.Fatal(err)
	}
	return loaded.(*Workflow)
}

func TestResolvedID(t *testing.T) {
	workflow := load(t, "id: main\nsteps:\n  - id: first\n  - id: '#other'\n")
	ids := []string{workflow.ID, workflow.Steps[0].ID, workflow.Steps[1].ID}
	expected := []string{location + "#main", location + "#main/first", location + "#other"}
	for i := range ids {
		if ids[i] != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], ids[i])
		}
	}
}

func TestMissingID(t *testing.T) {
	if workflow := load(t, "steps: []\n"); workflow.ID != location {
		t.Errorf("expected the document URI, got %q", workflow.ID)
	}
	_, err := LoadDocumentBytes([]byte("steps:\n  - {}\n"), location)
	if err == nil || !strings.Contains(err.Error(), "missing id") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestDuplicateID(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("steps:\n  - id: first\n  - id: first\n"), location)
	if err == nil || !strings.Contains(err.Error(), "Duplicate field 'first'") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestSubscope(t *testing.T) {
	workflow := load(t, "id: main\nsteps: []\nnested:\n  id: inner\n")
	if expected := location + "#main/run/inner"; workflow.Nested.ID != expected {
		t.Errorf("expected %q, got %q", expected, workflow.Nested.ID)
	}
}
