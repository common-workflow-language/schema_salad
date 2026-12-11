package salad

import (
	"reflect"
	"testing"
)

func load(t *testing.T, document string) any {
	loaded, err := LoadDocumentBytes([]byte(document), "param.yml")
	if err != nil {
		t.Fatal(err)
	}
	return loaded.(*Param).Spec
}

func TestTypeDSL(t *testing.T) {
	cases := map[string]string{
		"spec: string?\n":             "spec: ['null', string]\n",
		"spec: string[]\n":            "spec: {type: array, items: string}\n",
		"spec: int[]?\n":              "spec: ['null', {type: array, items: int}]\n",
		"spec: ['int?', 'string?']\n": "spec: ['null', int, string]\n",
	}
	for short, long := range cases {
		if got, expected := load(t, short), load(t, long); !reflect.DeepEqual(got, expected) {
			t.Errorf("%q: expected %#v, got %#v", short, expected, got)
		}
	}
}

func TestNestedArrayNeedsSaladVersion(t *testing.T) {
	if _, err := LoadDocumentBytes([]byte("spec: string[][]\n"), "param.yml"); err == nil {
		t.Fatal("expected a nested array to be rejected before v1.3")
	}
}
