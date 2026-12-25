package percent

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	for raw, want := range map[string]int64{
		"4,19": 419, "4.19": 419, "4,1": 410, "4": 400, "0,05": 5, "0": 0, " 36,5 % ": 3650,
	} {
		if got, err := Parse(raw); err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "-1", "4,199", "1.234,5", "cuatro", ",5", "4,", "9999999"} {
		if got, err := Parse(raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("Parse(%q) = %d, %v; want ErrInvalid", raw, got, err)
		}
	}
}

func TestFormat(t *testing.T) {
	for bps, want := range map[int64]string{419: "4,19", 410: "4,10", 4000: "40", 5: "0,05", 0: "0"} {
		if got := Format(bps); got != want {
			t.Errorf("Format(%d) = %q, want %q", bps, got, want)
		}
	}
}
