package phone

import (
	"errors"
	"testing"
)

func TestParseDigits(t *testing.T) {
	tests := []struct {
		name    string
		phone   string
		want    string
		wantErr bool
	}{
		{"ar national", "11 5555-0142", "5491155550142", false},
		{"ar national other area code", "221 555 1234", "5492215551234", false},
		{"ar trunk", "011 5555 0142", "5491155550142", false},
		{"ar international without 9", "+54 11 5555-0142", "5491155550142", false},
		{"ar international mobile", "+54 9 11 5555-0142", "5491155550142", false},
		{"ar already canonical", "5491155550142", "5491155550142", false},
		{"ar parentheses and dots", "+54 (9) 11.5555.0142", "5491155550142", false},
		{"us number", "+1 555 123 4567", "15551234567", false},
		{"uk number", "+44 20 7946 0958", "442079460958", false},
		{"spanish number", "+34 912 345 678", "34912345678", false},
		{"eight digits minimum", "12345678", "12345678", false},
		{"fifteen digits maximum", "123456789012345", "123456789012345", false},
		{"empty", "", "", true},
		{"blank", "   ", "", true},
		{"seven digits", "1234567", "", true},
		{"sixteen digits", "1234567890123456", "", true},
		{"letters", "11-5555-0142 int 9", "", true},
		{"symbols", "+54 9 11 5555-0142#", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := Parse(tt.phone)
			got := parsed.Digits()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidPhone) {
					t.Errorf("err = %v, want ErrInvalidPhone", err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestDisplay(t *testing.T) {
	for raw, want := range map[string]string{
		"11 5555-0142":      "+54 9 11 5555 0142",
		"221 555 1234":      "+54 9 221 555 1234",
		"2966 12 3456":      "+54 9 2966 12 3456",
		"+1 (555) 123-4567": "+15551234567",
	} {
		digits, err := Normalize(&raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := DisplayStored(digits); got != want {
			t.Errorf("%q shows as %q, want %q", raw, got, want)
		}
	}
}

func TestWhatsAppURLs(t *testing.T) {
	got, err := WhatsAppURL("011 5555-0142", "Hola, Ana: $ 5.000")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://wa.me/5491155550142?text=Hola%2C%20Ana%3A%20%24%205.000"
	if got != want {
		t.Errorf("WhatsAppURL = %q, want %q", got, want)
	}
	if got := ShareURL("Hola Ana"); got != "https://wa.me/?text=Hola%20Ana" {
		t.Errorf("ShareURL = %q", got)
	}
	if got := (Phone{}).WhatsAppURL("hola"); got != "" {
		t.Errorf("zero phone URL = %q, want empty", got)
	}
}

func TestBlankMeansNoNumber(t *testing.T) {
	blank := "  "
	for _, raw := range []*string{nil, &blank} {
		if got, err := Normalize(raw); got != nil || err != nil {
			t.Errorf("Normalize = %v, %v; want nil", got, err)
		}
	}
	if got := DisplayStored(nil); got != "" {
		t.Errorf("DisplayStored(nil) = %q", got)
	}
}
