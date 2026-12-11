package salad

import (
	"strings"
	"testing"
)

func TestLoadRecord(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("name: a\ncount: 2\nratio: 1.5\nactive: true\n"), "ok.yml")
	if err != nil {
		t.Fatal(err)
	}
	record := loaded.(*Record)
	if record.Name != "a" || record.Count != 2 || record.Ratio != 1.5 || !record.Active {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestInvalidRecord(t *testing.T) {
	cases := map[string]string{
		"name: a\ncount: two\nratio: 1.5\nactive: true\n":        "bad.yml:2:8: the `count` field is not valid because:",
		"name: a\nratio: 1.5\nactive: true\n":                    "missing required field `count`",
		"name: a\ncount: 2\nratio: 1.5\nactive: true\nsize: 1\n": "invalid field `size`, expected one of: `name`",
	}
	for document, message := range cases {
		_, err := LoadDocumentBytes([]byte(document), "bad.yml")
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("expected %q, got %v", message, err)
		}
	}
}
