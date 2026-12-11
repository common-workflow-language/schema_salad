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
	ids := []string{workflow.Id, workflow.Steps[0].Id, workflow.Steps[1].Id}
	expected := []string{location + "#main", location + "#main/first", location + "#other"}
	for i := range ids {
		if ids[i] != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], ids[i])
		}
	}
}

func TestMissingID(t *testing.T) {
	if workflow := load(t, "steps: []\n"); workflow.Id != location {
		t.Errorf("expected the document URI, got %q", workflow.Id)
	}
	_, err := LoadDocumentBytes([]byte("steps:\n  - {}\n"), location)
	if err == nil || !strings.Contains(err.Error(), "missing id") {
		t.Fatalf("unexpected error %v", err)
	}
}
