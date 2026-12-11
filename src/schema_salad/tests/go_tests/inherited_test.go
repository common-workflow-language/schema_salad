package salad

import "testing"

var _ int32 = Child{}.Id

func TestLoadParent(t *testing.T) {
	loaded, err := LoadDocumentBytes([]byte("id: 3\n"), "parent.yml")
	if err != nil {
		t.Fatal(err)
	}
	if parent := loaded.(*Parent); parent.Id != 3 {
		t.Fatalf("unexpected parent %+v", parent)
	}
}
