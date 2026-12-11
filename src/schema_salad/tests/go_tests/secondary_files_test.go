package salad

import (
	"reflect"
	"strings"
	"testing"
)

func load(t *testing.T, document string) any {
	loaded, err := LoadDocumentBytes([]byte(document), "input.yml")
	if err != nil {
		t.Fatal(err)
	}
	return loaded.(*Input).SecondaryFiles
}

func TestSecondaryFilesDSL(t *testing.T) {
	cases := map[string]string{
		"secondaryFiles: .bai\n":             "secondaryFiles: [{pattern: .bai}]\n",
		"secondaryFiles: [.bai, '.crai?']\n": "secondaryFiles: [{pattern: .bai}, {pattern: .crai, required: false}]\n",
		"secondaryFiles: {pattern: .bai}\n":  "secondaryFiles: [{pattern: .bai}]\n",
	}
	for short, long := range cases {
		if got, expected := load(t, short), load(t, long); !reflect.DeepEqual(got, expected) {
			t.Errorf("%q: expected %#v, got %#v", short, expected, got)
		}
	}
}

func TestInvalidPatternEntry(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("secondaryFiles: [{suffix: .bai}]\n"), "input.yml")
	if err == nil || !strings.Contains(err.Error(), "Unallowed values in secondaryFiles specification entry") {
		t.Fatalf("unexpected error %v", err)
	}
}
