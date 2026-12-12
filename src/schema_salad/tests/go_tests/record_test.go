package salad

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestLoadRecord(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: []\n"), "ok.yml")
	if err != nil {
		t.Fatal(err)
	}
	record := loaded.(*Record)
	if record.Name != "a" || record.Count != 2 || record.Ratio != 1.5 || !record.Active {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestLoadRecordFromURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		io.WriteString(writer, "name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: []\n")
	}))
	defer server.Close()
	loaded, err := LoadDocument(server.URL + "/ok.yml")
	if err != nil {
		t.Fatal(err)
	}
	if record := loaded.(*Record); record.Name != "a" {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestInvalidRecord(t *testing.T) {
	cases := map[string]string{
		"name: a\ncount: two\nratio: 1.5\nactive: true\nscores: []\n": "bad.yml:2:8: the `count` field is not valid because:",
		"name: a\nratio: 1.5\nactive: true\nscores: []\n":             "missing required field `count`",
		"name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: 1\n":    "Value is a int, but valid type for this field is an array.",
		"name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: [x]\n":  "array item is invalid because",
		"name: 5\ncount: 2\nratio: 1.5\nactive: true\nscores: []\n":   "Expected a str but got int",
		"- 1\n": "Value is a int, but valid type for this field is an object.",
		"name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: []\nbogus: 1\n": "invalid field `bogus`, expected one of: `name`",
	}
	for document, message := range cases {
		_, err := LoadDocumentBytes([]byte(document), "bad.yml")
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("expected %q, got %v", message, err)
		}
	}
}

func TestOptionalAndArrayFields(t *testing.T) {
	base := "name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: [1, [2.5, 3]]\n"
	loaded, err := LoadDocumentBytes([]byte(base), "missing.yml")
	if err != nil {
		t.Fatal(err)
	}
	record := loaded.(*Record)
	if record.Label != nil || record.Size != nil || record.Tags != nil {
		t.Fatalf("expected no optional values, got %+v", record)
	}
	if !slices.Equal(record.Scores, []float64{1, 2.5, 3}) {
		t.Fatalf("unexpected scores %v", record.Scores)
	}
	loaded, err = LoadDocumentBytes([]byte(base+"label: b\nsize: 4\ntags: [x, y]\nextra: {k: 1}\n"), "present.yml")
	if err != nil {
		t.Fatal(err)
	}
	record = loaded.(*Record)
	if _, ok := record.Extra.(map[string]any); !ok {
		t.Fatalf("unexpected extra %#v", record.Extra)
	}
	if *record.Label != "b" || *record.Size != 4 || !slices.Equal(record.Tags, []string{"x", "y"}) {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestEnum(t *testing.T) {
	base := "name: a\ncount: 2\nratio: 1.5\nactive: true\nscores: []\n"
	loaded, err := LoadDocumentBytes([]byte(base+"color: light_red\n"), "ok.yml")
	if err != nil {
		t.Fatal(err)
	}
	if color := loaded.(*Record).Color; color == nil || string(*color) != "light_red" {
		t.Fatalf("unexpected color %v", color)
	}
	_, err = LoadDocumentBytes([]byte(base+"color: blue\n"), "bad.yml")
	if err == nil || !strings.Contains(err.Error(), "Expected one of ('light_red', 'green')") {
		t.Fatalf("unexpected error %v", err)
	}
}
