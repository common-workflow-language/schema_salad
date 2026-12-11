package salad

import "testing"

func TestRecursiveUnion(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("value: {a: [1, null, {b: c}]}\n"), "union.yml")
	if err != nil {
		t.Fatal(err)
	}
	items := loaded.(*Holder).Value.(map[string]any)["a"].([]any)
	if items[0] != int32(1) || items[1] != nil || items[2].(map[string]any)["b"] != "c" {
		t.Fatalf("unexpected value %v", items)
	}
}

func TestUnmatchedUnion(t *testing.T) {
	if _, err := LoadDocumentBytes([]byte("value: true\n"), "union.yml"); err == nil {
		t.Fatal("expected an error")
	}
}
