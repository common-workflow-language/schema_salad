package salad

import "testing"

func TestRecordNamedAfterHelper(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("context: {contextValue: a}\n"), "names.yml")
	if err != nil {
		t.Fatal(err)
	}
	if names := loaded.(*Names); names.Context.ContextValue != "a" {
		t.Fatalf("unexpected names %+v", names)
	}
}
