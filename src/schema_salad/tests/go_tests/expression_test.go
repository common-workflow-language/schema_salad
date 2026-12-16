package salad

import (
	"strings"
	"testing"
)

func TestLoadExpression(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("when: $(inputs.flag)\nvalueFrom: ${ return 1; }\n"), "step.yml")
	if err != nil {
		t.Fatal(err)
	}
	step := loaded.(*Step)
	if *step.When != "$(inputs.flag)" || step.ValueFrom != "${ return 1; }" {
		t.Fatalf("unexpected step %+v", step)
	}
}

func TestInvalidExpression(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("when: 3\nvalueFrom: x\n"), "step.yml")
	if err == nil || !strings.Contains(err.Error(), "Expected a str but got int") {
		t.Fatalf("expected a type error, got %v", err)
	}
}
