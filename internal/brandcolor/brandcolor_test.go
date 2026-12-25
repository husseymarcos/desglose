package brandcolor

import "testing"

func TestText(t *testing.T) {
	for hex, want := range map[string]string{
		"#0a4dff": white, "#000000": white, "#b42318": white,
		"#767676": white, // 4.54, the lightest grey that passes
		"#777777": black, // 4.48
		"#ffffff": black, "#ffe600": black, "#8df5b5": black,
		"nope": black,
	} {
		if got := Text(hex); got != want {
			t.Errorf("Text(%s) = %s, want %s", hex, got, want)
		}
	}
}
