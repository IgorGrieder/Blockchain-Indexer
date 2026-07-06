package eth

import "testing"

func TestHexConversion(t *testing.T) {
	n, err := HexToInt64("0x10")
	if err != nil || n != 16 {
		t.Fatalf("got %d %v", n, err)
	}
	if Int64ToHex(4660) != "0x1234" {
		t.Fatal("bad encode")
	}
}
