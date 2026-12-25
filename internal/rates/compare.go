package rates

// Input is everything a comparison depends on. Money is in cents.
type Input struct {
	Lines     []Line
	TaxStatus TaxStatus
	VATBps    int64
	// WaitingCost adds, to both sides, what the money stops earning at
	// AnnualRateBps (TNA) until it settles.
	WaitingCost   bool
	AnnualRateBps int64
	Current       Offer
	Proposed      Offer
}

// Offer is what one side charges, before VAT.
type Offer struct {
	Rates       []Rate
	TerminalFee int64 // a month
}

// Line is the monthly volume of one payment method. A line without volume costs
// nothing and needs no rate.
type Line struct {
	Method       Method
	Installments int64
	Volume       int64
	// Charge is the commission copied from the merchant's statement. When set,
	// the current side uses it as is and ignores Current.Rates.
	Charge *Charge
	// These choose a rate when an offer has several settlements for the same
	// method and installments. Nil takes the only one there is.
	CurrentSettlement  *Settlement
	ProposedSettlement *Settlement
}

// Charge is a commission in pesos, fee and financing together.
type Charge struct {
	Amount      int64
	IncludesVAT bool
	Settlement  Settlement
}

// Result is the whole comparison. Savings keep their sign.
type Result struct {
	Version  int
	Lines    []LineResult
	Current  Totals
	Proposed Totals
	// VATIsCost is false for a responsable inscripto: VAT is still reported,
	// but left out of every Total and of the savings.
	VATIsCost      bool
	MonthlySavings int64
	AnnualSavings  int64 // a projection: twelve times the monthly one
	// DaysGainedTenths is how much sooner the money settles on average, in
	// tenths of a calendar day.
	DaysGainedTenths int64
}

type LineResult struct {
	Method       Method
	Installments int64
	Volume       int64
	Current      Cost
	Proposed     Cost
	Savings      int64
}

// Cost is what one line costs on one side.
type Cost struct {
	// Rate is nil for a line without volume. When RateDeduced, it was worked
	// out from a statement charge: show it or simulate with it, but the amounts
	// here come from the charge.
	Rate        *Rate
	RateDeduced bool
	Fee         int64 // for a statement charge, includes any financing
	Financing   int64
	VAT         int64
	Waiting     int64
	Total       int64
}

// Totals adds up the lines of one side, already rounded, and the terminal fee.
type Totals struct {
	Fee         int64
	Financing   int64
	TerminalFee int64
	VAT         int64 // includes TerminalVAT
	TerminalVAT int64
	Waiting     int64
	Total       int64
}

// Compare works out what the merchant pays today and what it would pay.
func Compare(in Input) (Result, error) {
	if err := in.validate(); err != nil {
		return Result{}, err
	}

	res := Result{
		Version:   Version,
		Lines:     make([]LineResult, 0, len(in.Lines)),
		VATIsCost: in.TaxStatus != ResponsableInscripto,
	}
	type lineKey struct {
		method       Method
		installments int64
		settlement   Settlement
	}
	seen := map[lineKey]bool{}
	var volume, weightedDays int64

	for _, line := range in.Lines {
		out := LineResult{Method: line.Method, Installments: line.Installments, Volume: line.Volume}
		if line.Volume > 0 {
			var err error
			if out.Current, err = in.currentCost(line); err != nil {
				return Result{}, line.fail(CurrentSide, err)
			}
			rate, err := findRate(in.Proposed.Rates, line, line.ProposedSettlement)
			if err != nil {
				return Result{}, line.fail(ProposedSide, err)
			}
			out.Proposed = in.rateCost(line.Volume, rate)
			out.Savings = out.Current.Total - out.Proposed.Total

			today := out.Current.Rate.Settlement
			key := lineKey{line.Method, line.Installments, today}
			if seen[key] {
				return Result{}, line.fail("", ErrDuplicateLine)
			}
			seen[key] = true

			volume += line.Volume
			weightedDays += line.Volume * (today.Calendar() - rate.Settlement.Calendar())
		}
		res.Current.add(out.Current)
		res.Proposed.add(out.Proposed)
		res.Lines = append(res.Lines, out)
	}

	in.addTerminal(&res.Current, in.Current.TerminalFee)
	in.addTerminal(&res.Proposed, in.Proposed.TerminalFee)
	res.MonthlySavings = res.Current.Total - res.Proposed.Total
	res.AnnualSavings = res.MonthlySavings * 12
	if weightedDays < 0 {
		res.DaysGainedTenths = -divRound(-weightedDays*10, volume)
	} else {
		res.DaysGainedTenths = divRound(weightedDays*10, volume)
	}
	return res, nil
}

func (in Input) validate() error {
	if !in.TaxStatus.valid() || !validShare(in.VATBps) ||
		in.AnnualRateBps < 0 || in.AnnualRateBps > MaxAnnualRateBps {
		return ErrInvalidInput
	}
	for _, offer := range []struct {
		side Side
		Offer
	}{{CurrentSide, in.Current}, {ProposedSide, in.Proposed}} {
		if offer.TerminalFee < 0 || offer.TerminalFee > MaxVolume {
			return ErrInvalidInput
		}
		if err := validateRates(offer.side, offer.Rates); err != nil {
			return err
		}
	}

	var volume int64
	for _, line := range in.Lines {
		if !line.Method.valid() || line.Installments < 1 {
			return line.fail("", ErrInvalidInput)
		}
		if line.Volume < 0 {
			return line.fail("", ErrInvalidVolume)
		}
		// Compared this way round so that the sum itself cannot overflow.
		if line.Volume > MaxVolume-volume {
			return ErrVolumeTooLarge
		}
		volume += line.Volume
		if line.Charge != nil && !line.Charge.valid(line.Volume) {
			return line.fail(CurrentSide, ErrInvalidCharge)
		}
	}
	if volume == 0 {
		return ErrInvalidVolume
	}
	return nil
}

func validateRates(side Side, rates []Rate) error {
	type rateKey struct {
		method       Method
		installments int64
		settlement   Settlement
	}
	seen := map[rateKey]bool{}
	for _, r := range rates {
		if !r.valid() {
			return &LineError{ErrInvalidRate, side, r.Method, r.Installments}
		}
		key := rateKey{r.Method, r.Installments, r.Settlement}
		if seen[key] {
			return &LineError{ErrDuplicateRate, side, r.Method, r.Installments}
		}
		seen[key] = true
	}
	return nil
}

// valid rejects a charge that takes more than the whole sale, a sign that the
// amounts were copied into the wrong fields. VAT may go on top of that.
func (c Charge) valid(volume int64) bool {
	limit := volume
	if c.IncludesVAT {
		limit *= 2
	}
	return c.Settlement.valid() && c.Amount >= 0 && c.Amount <= limit
}

func (l Line) fail(side Side, err error) error {
	return &LineError{err, side, l.Method, l.Installments}
}

func findRate(rates []Rate, line Line, settlement *Settlement) (Rate, error) {
	var found []Rate
	for _, r := range rates {
		if r.Method == line.Method && r.Installments == line.Installments &&
			(settlement == nil || r.Settlement == *settlement) {
			found = append(found, r)
		}
	}
	switch len(found) {
	case 0:
		return Rate{}, ErrMissingRate
	case 1:
		return found[0], nil
	default:
		return Rate{}, ErrAmbiguousRate
	}
}

func (in Input) currentCost(line Line) (Cost, error) {
	if line.Charge != nil {
		return in.chargeCost(line, *line.Charge)
	}
	rate, err := findRate(in.Current.Rates, line, line.CurrentSettlement)
	if err != nil {
		return Cost{}, err
	}
	return in.rateCost(line.Volume, rate), nil
}

func (in Input) rateCost(volume int64, rate Rate) Cost {
	cost := Cost{
		Rate:      &rate,
		Fee:       applyBps(volume, rate.FeeBps),
		Financing: applyBps(volume, rate.FinancingBps),
	}
	cost.VAT = applyBps(cost.Fee+cost.Financing, in.VATBps)
	return in.finish(cost, volume)
}

// chargeCost uses the statement's amount as is. Net and VAT always add up to an
// amount that included VAT.
func (in Input) chargeCost(line Line, charge Charge) (Cost, error) {
	cost := Cost{RateDeduced: true}
	if charge.IncludesVAT {
		cost.Fee = divRound(charge.Amount*10_000, 10_000+in.VATBps)
		cost.VAT = charge.Amount - cost.Fee
	} else {
		cost.Fee = charge.Amount
		cost.VAT = applyBps(charge.Amount, in.VATBps)
	}
	if cost.Fee > line.Volume {
		return Cost{}, ErrInvalidCharge
	}
	cost.Rate = &Rate{
		Method:       line.Method,
		Installments: line.Installments,
		Settlement:   charge.Settlement,
		FeeBps:       divRound(cost.Fee*10_000, line.Volume),
	}
	return in.finish(cost, line.Volume), nil
}

func (in Input) finish(cost Cost, volume int64) Cost {
	if in.WaitingCost {
		cost.Waiting = divRound(volume*in.AnnualRateBps*cost.Rate.Settlement.Calendar(), 10_000*365)
	}
	cost.Total = cost.Fee + cost.Financing + in.vatCost(cost.VAT) + cost.Waiting
	return cost
}

// vatCost is the part of the VAT that the merchant cannot get back.
func (in Input) vatCost(vat int64) int64 {
	if in.TaxStatus == ResponsableInscripto {
		return 0
	}
	return vat
}

func (in Input) addTerminal(t *Totals, fee int64) {
	t.TerminalFee = fee
	t.TerminalVAT = applyBps(fee, in.VATBps)
	t.VAT += t.TerminalVAT
	t.Total += fee + in.vatCost(t.TerminalVAT)
}

func (t *Totals) add(c Cost) {
	t.Fee += c.Fee
	t.Financing += c.Financing
	t.VAT += c.VAT
	t.Waiting += c.Waiting
	t.Total += c.Total
}
