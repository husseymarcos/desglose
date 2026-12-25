package rates

import (
	"errors"
	"fmt"
)

// Version identifies the calculation. Bump it whenever the same input could
// give a different result, so a snapshot says which one produced it.
const Version = 1

// DefaultVATBps is the general VAT rate, 21%.
const DefaultVATBps int64 = 2100

// Limits on the input. Together they keep every intermediate product inside
// int64: the largest is MaxVolume × MaxAnnualRateBps × MaxCalendarDays.
const (
	MaxVolume        int64 = 1_000_000_000_000 // cents a month: $ 10.000 millones
	MaxAnnualRateBps int64 = 20_000            // 200%
	MaxCalendarDays  int64 = 365
	maxShareBps      int64 = 10_000 // 100%
)

var (
	ErrMissingRate    = errors.New("rates: no rate for this payment method")
	ErrAmbiguousRate  = errors.New("rates: several rates match, choose a settlement")
	ErrDuplicateRate  = errors.New("rates: duplicate rate")
	ErrDuplicateLine  = errors.New("rates: duplicate line")
	ErrInvalidRate    = errors.New("rates: invalid rate")
	ErrInvalidVolume  = errors.New("rates: volume must be positive")
	ErrVolumeTooLarge = errors.New("rates: volume over the maximum")
	ErrInvalidCharge  = errors.New("rates: invalid statement charge")
	ErrInvalidMix     = errors.New("rates: mix must add up to 100%")
	ErrInvalidInput   = errors.New("rates: invalid input")
)

type Method string

const (
	Debit  Method = "debit"
	Credit Method = "credit"
	QR     Method = "qr"
)

func (m Method) valid() bool { return m == Debit || m == Credit || m == QR }

type DayUnit string

const (
	BusinessDays DayUnit = "business"
	CalendarDays DayUnit = "calendar"
)

// Settlement is how long after the sale the merchant gets the money. Its zero
// value is invalid: a rate without a settlement is not a rate.
type Settlement struct {
	Days int64
	Unit DayUnit
}

// Calendar converts to calendar days. For business days it is an approximation
// of 7 calendar days every 5, rounded up.
func (s Settlement) Calendar() int64 {
	if s.Unit == BusinessDays {
		return (s.Days*7 + 4) / 5
	}
	return s.Days
}

func (s Settlement) valid() bool {
	return (s.Unit == BusinessDays || s.Unit == CalendarDays) &&
		s.Days >= 0 && s.Days <= MaxCalendarDays && s.Calendar() <= MaxCalendarDays
}

// Rate is what a provider charges, before VAT, for one payment method, number
// of installments and settlement.
type Rate struct {
	Method       Method
	Installments int64 // 1 for a single payment
	Settlement   Settlement
	FeeBps       int64
	FinancingBps int64
}

func (r Rate) valid() bool {
	return r.Method.valid() && r.Installments >= 1 && r.Settlement.valid() &&
		validShare(r.FeeBps) && validShare(r.FinancingBps)
}

// TaxStatus is the merchant's tax condition. It decides whether VAT is a cost.
type TaxStatus string

const (
	Monotributista       TaxStatus = "monotributista"
	Exempt               TaxStatus = "exempt"
	ResponsableInscripto TaxStatus = "responsable_inscripto"
)

func (s TaxStatus) valid() bool {
	return s == Monotributista || s == Exempt || s == ResponsableInscripto
}

// Side is one half of the comparison.
type Side string

const (
	CurrentSide  Side = "current"
	ProposedSide Side = "proposed"
)

// LineError says which payment method a problem is about. Side is empty when
// the problem is not about one side.
type LineError struct {
	Err          error
	Side         Side
	Method       Method
	Installments int64
}

func (e *LineError) Error() string {
	where := fmt.Sprintf("%s in %d", e.Method, e.Installments)
	if e.Side != "" {
		where = string(e.Side) + " " + where
	}
	return fmt.Sprintf("%v (%s)", e.Err, where)
}

func (e *LineError) Unwrap() error { return e.Err }

func validShare(bps int64) bool { return bps >= 0 && bps <= maxShareBps }

// divRound divides rounding to the nearest integer, halves up. It takes n >= 0
// and d > 0.
func divRound(n, d int64) int64 { return (n + d/2) / d }

func applyBps(amount, bps int64) int64 { return divRound(amount*bps, 10_000) }
