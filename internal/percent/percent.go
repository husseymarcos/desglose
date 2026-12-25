// Package percent converts between a typed percentage and basis points.
package percent

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("percent: invalid percentage")

var pattern = regexp.MustCompile(`^(\d{1,6})(?:[.,](\d{1,2}))?$`)

// Parse reads "4,19" as 419. It takes a comma or a point and up to two decimals.
func Parse(raw string) (int64, error) {
	text := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	parts := pattern.FindStringSubmatch(text)
	if parts == nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalid, raw)
	}
	return strconv.ParseInt(parts[1]+(parts[2] + "00")[:2], 10, 64)
}

// Format writes 419 as "4,19" and 4000 as "40".
func Format(bps int64) string {
	if bps%100 == 0 {
		return strconv.FormatInt(bps/100, 10)
	}
	return fmt.Sprintf("%d,%02d", bps/100, bps%100)
}
