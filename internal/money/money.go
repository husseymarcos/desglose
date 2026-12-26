// Package money writes amounts that are already in cents. It never
// calculates: the rates engine owns every total, this package only
// spells one out in pesos.
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("money: invalid amount")

// Format writes cents as Argentine pesos: 12100000 becomes "$ 121.000",
// 123456 becomes "$ 1.234,56" and -500000 becomes "-$ 5.000". The sign
// goes before the peso sign so a negative saving reads as a subtraction.
func Format(cents int64) string {
	neg := cents < 0
	var abs uint64
	if neg {
		abs = uint64(-(cents + 1)) + 1
	} else {
		abs = uint64(cents)
	}
	pesos := abs / 100
	frac := abs % 100

	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString("$ ")
	b.WriteString(group(strconv.FormatUint(pesos, 10)))
	if frac != 0 {
		b.WriteByte(',')
		text := strconv.FormatUint(frac, 10)
		if len(text) == 1 {
			text = "0" + text
		}
		b.WriteString(text)
	}
	return b.String()
}

// Parse reads a typed peso amount into cents: "10000000", "10.000.000"
// and "5.000,50" are all accepted (dots group thousands, the comma
// separates up to two decimals). Anything else is ErrInvalid.
func Parse(raw string) (int64, error) {
	text := strings.TrimSpace(raw)
	whole, frac, hasFrac := strings.Cut(text, ",")
	whole = strings.ReplaceAll(whole, ".", "")
	if whole == "" || !digitsOnly(whole) {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, raw)
	}
	var cents int64
	if hasFrac {
		if len(frac) < 1 || len(frac) > 2 || !digitsOnly(frac) {
			return 0, fmt.Errorf("%w: %q", ErrInvalid, raw)
		}
		fracCents, err := strconv.ParseInt((frac + "00")[:2], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %q", ErrInvalid, raw)
		}
		cents = fracCents
	}
	pesos, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || pesos > (1<<63-1-cents)/100 {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, raw)
	}
	return pesos*100 + cents, nil
}

func digitsOnly(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

// group puts a dot every three digits from the right: "10000000" becomes
// "10.000.000".
func group(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	head := len(digits) % 3
	if head > 0 {
		b.WriteString(digits[:head])
	}
	for i := head; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// Signed writes a saving with its sign always visible: "+$ 121.000" or
// "-$ 5.000". Zero has no sign.
func Signed(cents int64) string {
	if cents > 0 {
		return "+" + Format(cents)
	}
	return Format(cents)
}
