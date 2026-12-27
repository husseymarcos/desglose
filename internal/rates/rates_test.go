package rates

import (
	"errors"
	"math"
	"math/big"
	"reflect"
	"slices"
	"testing"
)

func calendar(days int64) Settlement { return Settlement{days, CalendarDays} }
func business(days int64) Settlement { return Settlement{days, BusinessDays} }

func credit(feeBps int64, s Settlement) Rate {
	return Rate{Method: Credit, Installments: 1, Settlement: s, FeeBps: feeBps}
}

// example is the one in the spec: $ 10.000.000 in single-payment credit.
func example() Input {
	return Input{
		Lines:     []Line{{Method: Credit, Installments: 1, Volume: 1_000_000_000}},
		TaxStatus: Monotributista,
		VATBps:    DefaultVATBps,
		Current:   Offer{Rates: []Rate{credit(519, calendar(10))}},
		Proposed:  Offer{Rates: []Rate{credit(419, calendar(10))}},
	}
}

func compare(t *testing.T, in Input) Result {
	t.Helper()
	res, err := Compare(in)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func eq[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestSpecExample(t *testing.T) {
	res := compare(t, example())
	eq(t, "current", res.Current.Total, 62_799_000)
	eq(t, "proposed", res.Proposed.Total, 50_699_000)
	eq(t, "monthly", res.MonthlySavings, 12_100_000)
	eq(t, "annual", res.AnnualSavings, 145_200_000)
	eq(t, "version", res.Version, Version)
}

func TestTaxStatus(t *testing.T) {
	for _, tt := range []struct {
		status         TaxStatus
		total, savings int64
		vatIsCost      bool
	}{
		{Monotributista, 62_799_000, 12_100_000, true},
		{Exempt, 62_799_000, 12_100_000, true},
		{ResponsableInscripto, 51_900_000, 10_000_000, false},
	} {
		in := example()
		in.TaxStatus = tt.status
		res := compare(t, in)
		eq(t, string(tt.status)+" total", res.Current.Total, tt.total)
		eq(t, string(tt.status)+" savings", res.MonthlySavings, tt.savings)
		eq(t, string(tt.status)+" vat", res.Current.VAT, 10_899_000)
		eq(t, string(tt.status)+" vat is cost", res.VATIsCost, tt.vatIsCost)
	}
}

func TestRoundsHalfCentsUpOnEachLine(t *testing.T) {
	in := example()
	in.VATBps = 0
	in.Lines[0].Volume = 50 // 1% is half a cent
	in.Lines = append(in.Lines, Line{Method: Debit, Installments: 1, Volume: 50}, Line{Method: QR, Installments: 1, Volume: 49})
	rates := []Rate{credit(100, calendar(1)),
		{Method: Debit, Installments: 1, Settlement: calendar(1), FeeBps: 100},
		{Method: QR, Installments: 1, Settlement: calendar(1), FeeBps: 100}}
	in.Current.Rates, in.Proposed.Rates = rates, rates
	res := compare(t, in)
	eq(t, "credit", res.Lines[0].Current.Fee, 1)
	eq(t, "debit", res.Lines[1].Current.Fee, 1)
	eq(t, "qr", res.Lines[2].Current.Fee, 0)
	eq(t, "total", res.Current.Total, 2) // rounding the sum would give 1
}

func TestLinesAndTerminalAddUpToTotals(t *testing.T) {
	rates := func(shift int64) []Rate {
		return []Rate{
			{Debit, 1, business(1), 137 + shift, 0},
			{Credit, 1, business(8), 291 + shift, 0},
			{Credit, 3, business(2), 311 + shift, 1043},
			{QR, 1, calendar(0), 83 + shift, 0},
		}
	}
	for _, status := range []TaxStatus{Monotributista, ResponsableInscripto} {
		in := Input{
			Lines: []Line{
				{Method: Debit, Installments: 1, Volume: 123_456_789},
				{Method: Credit, Installments: 1, Volume: 98_765_431},
				{Method: Credit, Installments: 3, Volume: 33_333_333},
				{Method: QR, Installments: 1, Volume: 7},
			},
			TaxStatus: status, VATBps: DefaultVATBps, WaitingCost: true, AnnualRateBps: 3777,
			Current:  Offer{rates(50), 1_234_567},
			Proposed: Offer{rates(0), 765_433},
		}
		res := compare(t, in)
		var savings int64
		for _, side := range []struct {
			totals Totals
			cost   func(LineResult) Cost
		}{
			{res.Current, func(l LineResult) Cost { return l.Current }},
			{res.Proposed, func(l LineResult) Cost { return l.Proposed }},
		} {
			got := Totals{TerminalFee: side.totals.TerminalFee, TerminalVAT: side.totals.TerminalVAT, VAT: side.totals.TerminalVAT, Total: side.totals.TerminalFee}
			if res.VATIsCost {
				got.Total += side.totals.TerminalVAT
			}
			for _, l := range res.Lines {
				c := side.cost(l)
				got.Fee += c.Fee
				got.Financing += c.Financing
				got.VAT += c.VAT
				got.Waiting += c.Waiting
				got.Total += c.Total
			}
			eq(t, "totals", got, side.totals)
			parts := side.totals.Fee + side.totals.Financing + side.totals.TerminalFee + side.totals.Waiting
			if res.VATIsCost {
				parts += side.totals.VAT
			}
			eq(t, "components", parts, side.totals.Total)
		}
		for _, l := range res.Lines {
			savings += l.Savings
		}
		terminal := res.Current.TerminalFee - res.Proposed.TerminalFee
		if res.VATIsCost {
			terminal += res.Current.TerminalVAT - res.Proposed.TerminalVAT
		}
		eq(t, "savings", savings+terminal, res.MonthlySavings)
	}
}

func TestTerminalFeeCountsOnceWithVAT(t *testing.T) {
	in := example()
	in.Lines = append(in.Lines, Line{Method: Debit, Installments: 1, Volume: 100})
	debit := Rate{Method: Debit, Installments: 1, Settlement: calendar(1)}
	in.Current.Rates = append(in.Current.Rates, debit)
	in.Proposed.Rates = append(in.Proposed.Rates, debit)
	in.Current.TerminalFee = 1_000_000
	res := compare(t, in)
	eq(t, "current", res.Current.Total, 62_799_000+1_210_000)
	eq(t, "savings", res.MonthlySavings, 12_100_000+1_210_000)
}

func TestWaitingCostUsesTheRatesOwnSettlement(t *testing.T) {
	in := example()
	in.AnnualRateBps = 3650
	in.Current.Rates = []Rate{credit(519, business(10)), credit(619, calendar(2))}
	in.Lines[0].CurrentSettlement = &Settlement{10, BusinessDays}
	in.Proposed.Rates = []Rate{credit(419, calendar(2))}

	off := compare(t, in)
	eq(t, "waiting off", off.Current.Waiting, 0)
	eq(t, "savings off", off.MonthlySavings, 12_100_000)

	in.WaitingCost = true
	on := compare(t, in)
	// 0.1% a day on 1,000,000,000 cents: 14 calendar days against 2.
	eq(t, "current waiting", on.Current.Waiting, 14_000_000)
	eq(t, "proposed waiting", on.Proposed.Waiting, 2_000_000)
	eq(t, "savings on", on.MonthlySavings, 24_100_000)

	in.Lines[0].CurrentSettlement = &Settlement{2, CalendarDays}
	other := compare(t, in)
	eq(t, "other fee", other.Current.Fee, 61_900_000)
	eq(t, "other waiting", other.Current.Waiting, 2_000_000)
}

func TestSettlementsCompareInCalendarDays(t *testing.T) {
	for days, want := range []int64{0, 2, 3, 5, 6, 7, 9, 10, 12, 13, 14} {
		eq(t, "business", business(int64(days)).Calendar(), want)
		eq(t, "calendar", calendar(int64(days)).Calendar(), int64(days))
	}
	in := example()
	in.Current.Rates[0].Settlement = business(5)
	in.Proposed.Rates[0].Settlement = calendar(7)
	eq(t, "days gained", compare(t, in).DaysGainedTenths, 0)
}

func TestDaysGainedIsWeightedByVolume(t *testing.T) {
	in := example()
	in.Lines = []Line{{Method: Credit, Installments: 1, Volume: 200}, {Method: Debit, Installments: 1, Volume: 100}}
	in.Current.Rates = []Rate{credit(500, calendar(10)), {Method: Debit, Installments: 1, Settlement: calendar(1)}}
	in.Proposed.Rates = []Rate{credit(500, calendar(0)), {Method: Debit, Installments: 1, Settlement: calendar(1)}}
	eq(t, "gained", compare(t, in).DaysGainedTenths, 67) // 20/3
	in.Current, in.Proposed = in.Proposed, in.Current
	eq(t, "lost", compare(t, in).DaysGainedTenths, -67)
}

func TestSavingsKeepTheirSign(t *testing.T) {
	in := example()
	in.Current, in.Proposed = in.Proposed, in.Current
	res := compare(t, in)
	eq(t, "monthly", res.MonthlySavings, -12_100_000)
	eq(t, "annual", res.AnnualSavings, -145_200_000)
	eq(t, "line", res.Lines[0].Savings, -12_100_000)

	in.Proposed = in.Current
	eq(t, "zero", compare(t, in).MonthlySavings, 0)
}

func TestStatementCharge(t *testing.T) {
	for _, tt := range []struct {
		name                 string
		status               TaxStatus
		charge               Charge
		fee, vat, total, bps int64
	}{
		{"with VAT", Monotributista, Charge{1_000_001, true, calendar(10)}, 826_447, 173_554, 1_000_001, 268},
		{"without VAT", Monotributista, Charge{1_000_001, false, calendar(10)}, 1_000_001, 210_000, 1_210_001, 324},
		{"with VAT, responsable inscripto", ResponsableInscripto, Charge{1_000_001, true, calendar(10)}, 826_447, 173_554, 826_447, 268},
		{"free", Monotributista, Charge{0, true, calendar(10)}, 0, 0, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := example()
			in.TaxStatus = tt.status
			in.Current.Rates = nil
			in.Lines[0].Volume = 30_864_197
			in.Lines[0].Charge = &tt.charge
			got := compare(t, in).Lines[0].Current
			eq(t, "fee", got.Fee, tt.fee)
			eq(t, "vat", got.VAT, tt.vat)
			eq(t, "total", got.Total, tt.total)
			eq(t, "deduced", got.RateDeduced, true)
			eq(t, "rate", *got.Rate, credit(tt.bps, calendar(10)))
		})
	}
}

func TestLineWithoutVolumeNeedsNoRate(t *testing.T) {
	in := example()
	in.Lines = append(in.Lines, Line{Method: QR, Installments: 1})
	res := compare(t, in)
	eq(t, "savings", res.MonthlySavings, 12_100_000)
	eq(t, "lines", len(res.Lines), 2)
	eq(t, "qr", res.Lines[1], LineResult{Method: QR, Installments: 1})
}

func TestSameMethodWithTwoSettlements(t *testing.T) {
	in := example()
	in.Current.Rates = []Rate{credit(519, calendar(2)), credit(319, calendar(10))}
	in.Lines = []Line{
		{Method: Credit, Installments: 1, Volume: 10_000, CurrentSettlement: &Settlement{2, CalendarDays}},
		{Method: Credit, Installments: 1, Volume: 10_000, CurrentSettlement: &Settlement{10, CalendarDays}},
	}
	eq(t, "fee", compare(t, in).Current.Fee, 519+319)
}

func TestErrors(t *testing.T) {
	for _, tt := range []struct {
		name string
		edit func(*Input)
		want error
		side Side
	}{
		{"missing current", func(in *Input) { in.Current.Rates = nil }, ErrMissingRate, CurrentSide},
		{"missing proposed", func(in *Input) { in.Proposed.Rates[0].Installments = 3 }, ErrMissingRate, ProposedSide},
		{"missing settlement choice", func(in *Input) { in.Lines[0].ProposedSettlement = &Settlement{3, CalendarDays} }, ErrMissingRate, ProposedSide},
		{"ambiguous", func(in *Input) { in.Proposed.Rates = append(in.Proposed.Rates, credit(1, calendar(1))) }, ErrAmbiguousRate, ProposedSide},
		{"duplicate rate", func(in *Input) { in.Current.Rates = append(in.Current.Rates, credit(1, calendar(10))) }, ErrDuplicateRate, CurrentSide},
		{"rate without settlement", func(in *Input) { in.Current.Rates[0].Settlement = Settlement{} }, ErrInvalidRate, CurrentSide},
		{"settlement over a year", func(in *Input) { in.Current.Rates[0].Settlement = business(261) }, ErrInvalidRate, CurrentSide},
		{"huge settlement", func(in *Input) { in.Current.Rates[0].Settlement = business(math.MaxInt64) }, ErrInvalidRate, CurrentSide},
		{"negative rate", func(in *Input) { in.Proposed.Rates[0].FeeBps = -1 }, ErrInvalidRate, ProposedSide},
		{"duplicate line", func(in *Input) { in.Lines = append(in.Lines, in.Lines[0]) }, ErrDuplicateLine, ""},
		{"negative volume", func(in *Input) { in.Lines[0].Volume = -1 }, ErrInvalidVolume, ""},
		{"zero volume", func(in *Input) { in.Lines[0].Volume = 0 }, ErrInvalidVolume, ""},
		{"no lines", func(in *Input) { in.Lines = nil }, ErrInvalidVolume, ""},
		{"volume over the maximum", func(in *Input) { in.Lines[0].Volume = MaxVolume + 1 }, ErrVolumeTooLarge, ""},
		{"sum over the maximum", func(in *Input) {
			in.Lines = append(in.Lines, Line{Method: Debit, Installments: 1, Volume: math.MaxInt64})
		}, ErrVolumeTooLarge, ""},
		{"charge over the volume", func(in *Input) { in.Lines[0].Charge = &Charge{1_000_000_001, false, calendar(1)} }, ErrInvalidCharge, CurrentSide},
		{"net charge over the volume", func(in *Input) { in.Lines[0].Charge = &Charge{1_300_000_000, true, calendar(1)} }, ErrInvalidCharge, CurrentSide},
		{"charge without volume", func(in *Input) {
			in.Lines = append(in.Lines, Line{Method: QR, Installments: 1, Charge: &Charge{1, true, calendar(1)}})
		}, ErrInvalidCharge, CurrentSide},
		{"charge without settlement", func(in *Input) { in.Lines[0].Charge = &Charge{Amount: 1} }, ErrInvalidCharge, CurrentSide},
		{"unknown method", func(in *Input) { in.Lines[0].Method = "cash" }, ErrInvalidInput, ""},
		{"no tax status", func(in *Input) { in.TaxStatus = "" }, ErrInvalidInput, ""},
		{"annual rate over the maximum", func(in *Input) { in.AnnualRateBps = MaxAnnualRateBps + 1 }, ErrInvalidInput, ""},
		{"negative terminal fee", func(in *Input) { in.Current.TerminalFee = -1 }, ErrInvalidInput, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := example()
			tt.edit(&in)
			res, err := Compare(in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if !reflect.DeepEqual(res, Result{}) {
				t.Error("returned a result along with the error")
			}
			if tt.side != "" {
				var line *LineError
				if !errors.As(err, &line) || line.Side != tt.side {
					t.Errorf("err = %#v, want side %s", err, tt.side)
				}
			}
		})
	}
}

func TestMissingRateSaysWhich(t *testing.T) {
	in := example()
	in.Proposed.Rates = nil
	_, err := Compare(in)
	eq(t, "message", err.Error(), "rates: no rate for this payment method (proposed credit in 1)")
}

// TestMaximumsDoNotOverflow repeats the arithmetic with big.Int at every limit.
func TestMaximumsDoNotOverflow(t *testing.T) {
	rounded := func(d int64, factors ...int64) int64 {
		n := big.NewInt(1)
		for _, f := range factors {
			n.Mul(n, big.NewInt(f))
		}
		n.Add(n, big.NewInt(d/2))
		return n.Quo(n, big.NewInt(d)).Int64()
	}
	top := Rate{Credit, 1, calendar(MaxCalendarDays), 10_000, 10_000}
	in := Input{
		Lines:     []Line{{Method: Credit, Installments: 1, Volume: MaxVolume}},
		TaxStatus: Monotributista, VATBps: 10_000,
		WaitingCost: true, AnnualRateBps: MaxAnnualRateBps,
		Current:  Offer{[]Rate{top}, MaxVolume},
		Proposed: Offer{Rates: []Rate{credit(0, calendar(0))}},
	}
	res := compare(t, in)
	waiting := rounded(3_650_000, MaxVolume, MaxAnnualRateBps, MaxCalendarDays)
	eq(t, "waiting", res.Current.Waiting, waiting)
	eq(t, "total", res.Current.Total, 6*MaxVolume+waiting)
	eq(t, "annual", res.AnnualSavings, 12*(6*MaxVolume+waiting))
	eq(t, "days", res.DaysGainedTenths, 3650)

	in.Lines[0].Charge = &Charge{2 * MaxVolume, true, calendar(MaxCalendarDays)}
	charged := compare(t, in).Lines[0].Current
	eq(t, "charge fee", charged.Fee, MaxVolume)
	eq(t, "charge rate", charged.Rate.FeeBps, 10_000)
}

func TestSplitVolume(t *testing.T) {
	for _, tt := range []struct {
		volume    int64
		mix, want []int64
	}{
		{1000, []int64{5000, 3000, 2000}, []int64{500, 300, 200}},
		{100, []int64{3333, 3334, 3333}, []int64{33, 34, 33}},
		{101, []int64{2500, 5000, 2500}, []int64{25, 51, 25}},
		{101, []int64{5000, 5000}, []int64{51, 50}},
		{1, []int64{0, 5000, 5000}, []int64{0, 1, 0}},
		{MaxVolume, []int64{10_000, 0}, []int64{MaxVolume, 0}},
	} {
		got, err := SplitVolume(tt.volume, tt.mix)
		if err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("SplitVolume(%d, %v) = %v, %v; want %v", tt.volume, tt.mix, got, err, tt.want)
		}
	}
	for _, tt := range []struct {
		volume int64
		mix    []int64
		want   error
	}{
		{100, []int64{5000, 4999}, ErrInvalidMix},
		{100, []int64{5000, 5001}, ErrInvalidMix},
		{100, []int64{-1, 10_001}, ErrInvalidMix},
		{100, nil, ErrInvalidMix},
		{0, []int64{10_000}, ErrInvalidVolume},
		{-1, []int64{10_000}, ErrInvalidVolume},
		{MaxVolume + 1, []int64{10_000}, ErrVolumeTooLarge},
	} {
		if _, err := SplitVolume(tt.volume, tt.mix); !errors.Is(err, tt.want) {
			t.Errorf("SplitVolume(%d, %v) err = %v, want %v", tt.volume, tt.mix, err, tt.want)
		}
	}
}

func TestMixSharesSumToOneHundred(t *testing.T) {
	for _, tt := range []struct {
		volumes []int64
		want    []int64
	}{
		{[]int64{1_000_000_000}, []int64{10000}},
		{[]int64{600, 400}, []int64{6000, 4000}},
		{[]int64{1, 1, 1}, []int64{3334, 3333, 3333}},
		{[]int64{0, 500, 500}, []int64{0, 5000, 5000}},
	} {
		got, err := MixShares(tt.volumes)
		if err != nil {
			t.Fatalf("MixShares(%v): %v", tt.volumes, err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("MixShares(%v) = %v, want %v", tt.volumes, got, tt.want)
		}
	}
	var sum int64
	got, _ := MixShares([]int64{7, 11, 13})
	for _, s := range got {
		sum += s
	}
	if sum != 10000 {
		t.Errorf("MixShares shares sum to %d, want 10000", sum)
	}
	if _, err := MixShares([]int64{0, 0}); !errors.Is(err, ErrInvalidVolume) {
		t.Errorf("zero volumes error = %v, want ErrInvalidVolume", err)
	}
	if _, err := MixShares(nil); !errors.Is(err, ErrInvalidMix) {
		t.Errorf("empty volumes error = %v, want ErrInvalidMix", err)
	}
}
