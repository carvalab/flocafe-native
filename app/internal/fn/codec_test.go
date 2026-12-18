package fn

import (
	"encoding/json"
	"reflect"
	"testing"
)

type sampleItem struct {
	ProductID string  `json:"ignored"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type sampleInput struct {
	TableID string       `json:"tableID"`
	Items   []sampleItem `json:"items"`
	Note    string       `json:"note"`
}

func TestEncodeDecodeLowerCamelRoundTrip(t *testing.T) {
	in := sampleInput{
		TableID: "t-1",
		Items:   []sampleItem{{ProductID: "p-1", Quantity: 2, Price: 3.5}},
		Note:    "no sugar",
	}
	b, err := EncodeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["tableID"] != "t-1" || raw["note"] != "no sugar" {
		t.Fatalf("encoded = %s, want lowerCamel keys", b)
	}
	item, _ := raw["items"].([]any)[0].(map[string]any)
	if item["productID"] != "p-1" {
		t.Fatalf("encoded item = %v, want productID", item)
	}

	// TSX sends lowerCamel keys with a numeric qty and no json tag help.
	wire := []byte(`{"tableID":"t-2","items":[{"productID":"p-2","quantity":3,"price":4}],"note":null}`)
	v, err := DecodeJSON(wire, reflect.TypeOf(sampleInput{}))
	if err != nil {
		t.Fatal(err)
	}
	got := v.Interface().(sampleInput)
	if got.TableID != "t-2" || len(got.Items) != 1 || got.Items[0].ProductID != "p-2" ||
		got.Items[0].Quantity != 3 || got.Items[0].Price != 4 || got.Note != "" {
		t.Fatalf("decoded = %+v", got)
	}
}
