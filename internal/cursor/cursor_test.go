package cursor

import "testing"

func TestCursorRoundTrip(t *testing.T) {
	c := Cursor{BlockNumber: 7, TxIndex: 2}
	got, err := Decode(Encode(c))
	if err != nil || got != c {
		t.Fatalf("%+v %v", got, err)
	}
}
