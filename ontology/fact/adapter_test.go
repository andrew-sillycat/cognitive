package fact

import "testing"

func TestBuiltinAdaptersSatisfyContract(t *testing.T) {
	adapters := BuiltinAdapters()
	if len(adapters) != 2 {
		t.Fatalf("got %d adapters", len(adapters))
	}
	for _, adapter := range adapters {
		if err := adapter.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
