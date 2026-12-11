package salad

import "testing"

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
