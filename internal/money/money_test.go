package money

import "testing"

func TestFormat(t *testing.T) {
	for cents, want := range map[int64]string{
		0:             "$ 0",
		1:             "$ 0,01",
		50:            "$ 0,50",
		100:           "$ 1",
		123456:        "$ 1.234,56",
		100000:        "$ 1.000",
		12_100_000:    "$ 121.000",
		627_990_00:    "$ 627.990",
		1_000_000_000: "$ 10.000.000",
		-500_000:      "-$ 5.000",
		-1:            "-$ 0,01",
		-123_456_78:   "-$ 123.456,78",
	} {
		if got := Format(cents); got != want {
			t.Errorf("Format(%d) = %q, want %q", cents, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	for raw, want := range map[string]int64{
		"10000000":   1_000_000_000,
		"10.000.000": 1_000_000_000,
		"5.000,50":   500_050,
		"5,5":        550,
		"0":          0,
		" 121.000 ":  12_100_000,
	} {
		got, err := Parse(raw)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "-5", "abc", "1,234", "1.2.3,4,5", ","} {
		if _, err := Parse(raw); err == nil {
			t.Errorf("Parse(%q) accepted, want error", raw)
		}
	}
}

func TestSigned(t *testing.T) {
	for cents, want := range map[int64]string{
		12_100_000: "+$ 121.000",
		-500_000:   "-$ 5.000",
		0:          "$ 0",
	} {
		if got := Signed(cents); got != want {
			t.Errorf("Signed(%d) = %q, want %q", cents, got, want)
		}
	}
}
