// Package phone decides what a typed WhatsApp number means. Every stored number
// goes through it, so all of them can build a wa.me link.
package phone

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var ErrInvalidPhone = errors.New("phone: invalid WhatsApp phone number")

// Phone is a validated WhatsApp number in canonical digits-only form:
// country code plus subscriber number, no formatting (5491155550142).
type Phone struct {
	digits string
}

// Parse validates a number typed in any common format and returns its
// canonical form. Formatting characters (spaces, "+", "-", "(", ")",
// ".") are stripped; anything else is rejected. Argentine numbers typed
// without the full international mobile format — national ("11 5555-0142"),
// trunk-prefixed ("011 5555 0142"), or international without the mobile 9
// ("+54 11 5555-0142") — are upgraded to 549 + ten national digits. Any
// other number must already carry its country code and passes through
// stripped of formatting. The result always has 8 to 15 digits.
func Parse(raw string) (Phone, error) {
	digits, err := phoneDigits(raw)
	if err != nil {
		return Phone{}, err
	}
	if national, ok := arNational(digits); ok {
		return Phone{digits: "549" + national}, nil
	}
	if len(digits) < 8 || len(digits) > 15 {
		return Phone{}, fmt.Errorf("%w: %q", ErrInvalidPhone, raw)
	}
	return Phone{digits: digits}, nil
}

// ParseOptional is Parse for a field that may stay empty: blank text reports
// present=false instead of an error.
func ParseOptional(raw string) (parsed Phone, present bool, err error) {
	if strings.TrimSpace(raw) == "" {
		return Phone{}, false, nil
	}
	parsed, err = Parse(raw)
	return parsed, true, err
}

// Digits returns the canonical digits-only form (5491155550142).
func (p Phone) Digits() string { return p.digits }

// Display returns a human-readable international form: "+54 9 11 5555 0142"
// for AR numbers, "+" plus the canonical digits otherwise.
func (p Phone) Display() string {
	if p.digits == "" {
		return ""
	}
	if national, ok := strings.CutPrefix(p.digits, "549"); ok && len(national) == 10 {
		return "+54 9 " + formatNational(national)
	}
	return "+" + p.digits
}

func phoneDigits(raw string) (string, error) {
	var digits strings.Builder
	for _, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case strings.ContainsRune("+ -().", r):
		default:
			return "", fmt.Errorf("%w: %q", ErrInvalidPhone, raw)
		}
	}
	return digits.String(), nil
}

func arNational(digits string) (string, bool) {
	switch {
	case strings.HasPrefix(digits, "549"):
		digits = digits[len("549"):]
	case strings.HasPrefix(digits, "54"):
		digits = digits[len("54"):]
	case strings.HasPrefix(digits, "0"):
		digits = digits[len("0"):]
	}
	if len(digits) == 10 && !strings.HasPrefix(digits, "0") {
		return digits, true
	}
	return "", false
}

// fourDigitAreaCode matches national numbers whose area code has four
// digits, from libphonenumber's Argentina metadata:
// https://github.com/google/libphonenumber/blob/master/resources/PhoneNumberMetadata.xml
var fourDigitAreaCode = regexp.MustCompile(`^(?:` +
	`2(?:[23]02|6(?:[25]|4(?:64|[78]))|9(?:[02356]|4(?:[0268]|5[2-6])|72|8[23]))|` +
	`3(?:3[28]|4(?:[04679]|3(?:5(?:4[0-25689]|[56])|[78])|58|8[2379])|` +
	`5(?:[2467]|3[237]|8(?:[23]|4(?:[45]|60)|5(?:4[0-39]|5|64)))|7[1-578]|` +
	`8(?:[2469]|3[278]|54(?:4|5[13-7]|6[89])|86[3-6]))|` +
	`2(?:2[24-9]|3[1-59]|47)|38(?:[58][78]|7[378])|3(?:454|85[56])[46]|` +
	`3(?:4(?:36|5[56])|8(?:[38]5|76))[4-6]` +
	`)`)

func formatNational(national string) string {
	switch {
	case len(national) != 10:
		return national
	case strings.HasPrefix(national, "11"):
		return national[:2] + " " + national[2:6] + " " + national[6:]
	case fourDigitAreaCode.MatchString(national):
		return national[:4] + " " + national[4:6] + " " + national[6:]
	}
	return national[:3] + " " + national[3:6] + " " + national[6:]
}

// Normalize returns the digits to store for an optional field, nil when blank.
func Normalize(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	parsed, present, err := ParseOptional(*raw)
	if err != nil || !present {
		return nil, err
	}
	digits := parsed.Digits()
	return &digits, nil
}

// WhatsAppURL builds a wa.me link to this number with a pre-written
// message. The zero Phone has no link.
func (p Phone) WhatsAppURL(text string) string {
	if p.digits == "" {
		return ""
	}
	u := "https://wa.me/" + p.digits
	if text != "" {
		u += "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
	}
	return u
}

// WhatsAppURL parses raw (any format Parse accepts, including the
// canonical digits stored in the database) and builds its wa.me link.
func WhatsAppURL(raw, text string) (string, error) {
	p, err := Parse(raw)
	if err != nil {
		return "", err
	}
	return p.WhatsAppURL(text), nil
}

// ShareURL builds a wa.me link without a number: WhatsApp opens its
// share picker with the message written, for sending to whoever the
// sender chooses. Used when a gestor shares a proposal link to a
// merchant whose number Desglose does not know.
func ShareURL(text string) string {
	if text == "" {
		return "https://wa.me/"
	}
	return "https://wa.me/?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

// DisplayStored formats a number saved by Normalize, "" for none.
func DisplayStored(digits *string) string {
	if digits == nil {
		return ""
	}
	return Phone{digits: *digits}.Display()
}
