package salad

import (
	"strings"
	"testing"
)

const namespaces = "$namespaces: {cft: 'https://example.com/classFieldTest#'}\n"

func TestClassField(t *testing.T) {
	for _, class := range []string{"ClassFieldString", "cft:ClassFieldString", "https://example.com/classFieldTest#ClassFieldString"} {
		loaded, err := LoadDocumentBytes([]byte(namespaces+"class: "+class+"\n"), "ok.yml")
		if err != nil {
			t.Fatal(err)
		}
		if value := loaded.(*ClassFieldString); value.Class != "ClassFieldString" {
			t.Errorf("unexpected class %q", value.Class)
		}
	}
	loaded, err := LoadDocumentBytes([]byte("class: ClassFieldEnum\n"), "ok.yml")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.(*ClassFieldEnum); !ok {
		t.Fatalf("unexpected document %#v", loaded)
	}
}

func TestWrongClass(t *testing.T) {
	cases := map[string]string{
		"class: Nope\n":                    "contains undefined reference to",
		"class: mailto:nope@example.com\n": "tried `ClassFieldString` but",
	}
	for document, message := range cases {
		_, err := LoadDocumentBytes([]byte(document), "bad.yml")
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("expected %q, got %v", message, err)
		}
	}
}

func TestSharedTerm(t *testing.T) {
	const uri = "https://example.com/shared"
	ctx := &parseContext{namespaces: map[string]string{"first": uri, "second": uri, "third": uri}}
	for range 100 {
		if term, err := ctx.term(uri); err != nil || term != "third" {
			t.Fatalf("unexpected term %q %v", term, err)
		}
	}
}
