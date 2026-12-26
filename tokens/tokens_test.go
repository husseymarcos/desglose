package tokens

import (
	"encoding/hex"
	"testing"
)

func TestNewIsLongRandomHex(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 64 {
		t.Errorf("len = %d, want 64", len(a))
	}
	if _, err := hex.DecodeString(a); err != nil {
		t.Errorf("token is not hex: %v", err)
	}
	if a == b {
		t.Error("two tokens are equal")
	}
}
