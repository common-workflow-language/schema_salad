package salad

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

var (
	_ Product = (*ByWeight)(nil)
	_ Product = (*ByCount)(nil)
)

func TestLoadBasket(t *testing.T) {
	loaded, err := LoadDocument("basket.yml")
	if err != nil {
		t.Fatal(err)
	}
	products := loaded.(*Basket).Basket
	if len(products) != 2 {
		t.Fatalf("unexpected products %v", products)
	}
	bananas, ok := products[0].(*ByWeight)
	if !ok || bananas.Product != "bananas" || bananas.Weight != 1 {
		t.Fatalf("unexpected first product %#v", products[0])
	}
	cucumbers, ok := products[1].(*ByCount)
	if !ok || cucumbers.Count != 3 || string(cucumbers.Per) != "item" {
		t.Fatalf("unexpected second product %#v", products[1])
	}
}

func TestUnknownProduct(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("basket:\n  - product: kiwi\n    price: 1.5\n"), "bad.yml")
	if err == nil {
		t.Fatal("expected an abstract product to be rejected")
	}
}

func TestGraphDocument(t *testing.T) {
	document := "$graph:\n  - basket: []\n  - basket: []\n"
	loaded, err := LoadDocumentBytes([]byte(document), "graph.yml")
	if err != nil {
		t.Fatal(err)
	}
	if baskets := loaded.([]*Basket); len(baskets) != 2 {
		t.Fatalf("unexpected graph %v", baskets)
	}
}

func TestImportAndInclude(t *testing.T) {
	directory := t.TempDir()
	files := map[string]string{
		"main.yml": "basket:\n  - $import: more.yml\n",
		"more.yml": "- product: {$include: name.txt}\n  price: 1.5\n  per: item\n  count: 2\n",
		"name.txt": "kiwi",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := LoadDocument(filepath.Join(directory, "main.yml"))
	if err != nil {
		t.Fatal(err)
	}
	products := loaded.(*Basket).Basket
	if len(products) != 1 || products[0].(*ByCount).Product != "kiwi" {
		t.Fatalf("unexpected products %#v", products)
	}
}

func TestErrorCauses(t *testing.T) {
	_, err := LoadDocumentBytes([]byte("basket:\n  - $import: gone.yml\n"), "main.yml")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unexpected error %v", err)
	}
}
