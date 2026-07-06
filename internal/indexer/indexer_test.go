package indexer

import "testing"

func TestAddressNormalization(t *testing.T) {
	a, err := NormalizeAddress("0xABCDEFabcdefABCDEFabcdefABCDEFabcdefABCD")
	if err != nil {
		t.Fatal(err)
	}
	if a != "0xabcdefabcdefabcdefabcdefabcdefabcdefabcd" {
		t.Fatal(a)
	}
}
func TestReorgDetected(t *testing.T) {
	if !ReorgDetected(StoredBlock{Number: 1, Hash: "0xold"}, "0xnew") {
		t.Fatal("expected reorg")
	}
	if ReorgDetected(StoredBlock{Number: 1, Hash: "0xok"}, "0xok") {
		t.Fatal("unexpected reorg")
	}
}
