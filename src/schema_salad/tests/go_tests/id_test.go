package salad

import (
	"os"
	"path/filepath"
	"reflect"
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

func TestSave(t *testing.T) {
	workflow := load(t, "id: main\nsteps:\n  - id: first\n")
	expected := map[string]any{"id": "main", "steps": []any{map[string]any{"id": "first"}}}
	if saved := Save(workflow, location, true); !reflect.DeepEqual(saved, expected) {
		t.Errorf("expected %v, got %v", expected, saved)
	}
	absolute := Save(workflow, location, false).(map[string]any)
	if absolute["id"] != location+"#main" {
		t.Errorf("unexpected id %v", absolute["id"])
	}
}

func TestBlankNodeID(t *testing.T) {
	const blank = "_:50fd8fbc-9201-447f-bfbf-07e1180f9a1e"
	if workflow := load(t, "id: '"+blank+"'\nsteps: []\n"); workflow.ID != blank {
		t.Errorf("expected %q, got %q", blank, workflow.ID)
	}
}

func TestImportFragment(t *testing.T) {
	directory := t.TempDir()
	files := map[string]string{
		"main.yml":  "steps:\n  - $import: other.yml#second\n",
		"other.yml": "$graph:\n  - id: first\n  - id: second\n",
		"lost.yml":  "steps:\n  - $import: other.yml#third\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := LoadDocument(filepath.Join(directory, "main.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if steps := loaded.(*Workflow).Steps; len(steps) != 1 || !strings.HasSuffix(steps[0].ID, "other.yml#second") {
		t.Fatalf("unexpected steps %v", steps)
	}
	_, err = LoadDocument(filepath.Join(directory, "lost.yml"))
	if err == nil || !strings.Contains(err.Error(), "no entry with id") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestSaveNumberKeys(t *testing.T) {
	saved := Save(map[any]any{1: "a", 2: "b"}, location, true)
	expected := map[string]any{"1": "a", "2": "b"}
	if !reflect.DeepEqual(saved, expected) {
		t.Errorf("expected %v, got %v", expected, saved)
	}
}

func TestSaveEscapedPath(t *testing.T) {
	const base = "file:///tmp/main.yml"
	if saved := relativeURI("file:///tmp/a%23b.txt", base, 0); saved != "a%23b.txt" {
		t.Errorf("unexpected link %q", saved)
	}
}
