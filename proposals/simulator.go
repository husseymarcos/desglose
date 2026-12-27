package proposals

import (
	"fmt"
	"strings"

	"app/internal/money"
	"app/internal/percent"
	"app/internal/rates"
	"app/models"
)

// DeducedSimulationNotice explains why a simulation on a real-situation
// proposal uses the deduced rate instead of the copied pesos.
const DeducedSimulationNotice = "Esta propuesta sale de una liquidación: la simulación usa la tasa deducida de tus importes."

// SimulatorLine is one payment method the merchant can move in the
// simulator. MixBps is the starting share in basis points.
type SimulatorLine struct {
	Key          string `json:"key"`
	Method       string `json:"method"`
	Installments int64  `json:"installments"`
	Label        string `json:"label"`
	MixBps       int64  `json:"mix_bps"`
	MixLabel     string `json:"mix_label"`
}

// SimulatorView is the simulator's starting state, read from the
// snapshot. The calculations happen on the server.
type SimulatorView struct {
	Lines         []SimulatorLine `json:"lines"`
	VolumeInput   string          `json:"volume_input"`
	VolumeLabel   string          `json:"volume_label"`
	Deduced       bool            `json:"deduced"`
	DeducedNotice string          `json:"deduced_notice,omitempty"`
}

// SimulatorFor builds the initial volume, mix and labels of the
// simulator from the snapshot's frozen input.
func SimulatorFor(snap models.Snapshot) SimulatorView {
	active := activeLineIndexes(snap.Input)
	volumes := make([]int64, 0, len(active))
	for _, i := range active {
		volumes = append(volumes, snap.Input.Lines[i].Volume)
	}
	shares, err := rates.MixShares(volumes)
	if err != nil {
		shares = make([]int64, len(volumes))
	}
	sim := SimulatorView{}
	var total int64
	for n, i := range active {
		line := snap.Input.Lines[i]
		total += line.Volume
		if line.Charge != nil {
			sim.Deduced = true
		}
		share := int64(0)
		if n < len(shares) {
			share = shares[n]
		}
		sim.Lines = append(sim.Lines, SimulatorLine{
			Key:    fmt.Sprintf("%s-%d-%d", line.Method, line.Installments, i),
			Method: string(line.Method), Installments: line.Installments,
			Label:  methodLabel(line.Method, line.Installments),
			MixBps: share, MixLabel: percent.Format(share) + "%",
		})
	}
	sim.VolumeInput = editablePesos(total)
	sim.VolumeLabel = money.Format(total)
	if sim.Deduced {
		sim.DeducedNotice = DeducedSimulationNotice
	}
	return sim
}

// Simulate recalculates the proposal with another monthly volume and
// another mix, using the frozen rates from the snapshot and the same
// engine as every other calculation. A real-situation line uses its
// deduced rate so the cost scales with the simulated volume. The
// snapshot itself is never modified.
func Simulate(snap models.Snapshot, volume int64, mix []int64, waiting bool) (rates.Result, bool, error) {
	active := activeLineIndexes(snap.Input)
	if len(active) == 0 {
		return rates.Result{}, false, rates.ErrInvalidVolume
	}
	if len(mix) != len(active) {
		return rates.Result{}, false, rates.ErrInvalidMix
	}
	parts, err := rates.SplitVolume(volume, mix)
	if err != nil {
		return rates.Result{}, false, err
	}

	input := snap.Input
	input.WaitingCost = waiting
	if waiting && input.AnnualRateBps == 0 && snap.AnnualRateBps != nil {
		input.AnnualRateBps = *snap.AnnualRateBps
	}
	lines := make([]rates.Line, 0, len(active))
	currentRates := append([]rates.Rate(nil), snap.Input.Current.Rates...)
	deduced := false
	for n, orig := range active {
		line := snap.Input.Lines[orig]
		line.Volume = parts[n]
		if line.Charge != nil {
			deduced = true
			if rate, ok := deducedRate(snap, orig); ok {
				if !hasRate(currentRates, rate) {
					currentRates = append(currentRates, rate)
				}
			} else {
				return rates.Result{}, false, rates.ErrInvalidCharge
			}
			line.Charge = nil
		}
		lines = append(lines, line)
	}
	input.Lines = lines
	input.Current = rates.Offer{TerminalFee: snap.Input.Current.TerminalFee, Rates: currentRates}
	res, err := rates.Compare(input)
	if err != nil {
		return rates.Result{}, false, err
	}
	return res, deduced, nil
}

func activeLineIndexes(input rates.Input) []int {
	var out []int
	for i, line := range input.Lines {
		if line.Volume > 0 {
			out = append(out, i)
		}
	}
	return out
}

func deducedRate(snap models.Snapshot, orig int) (rates.Rate, bool) {
	if orig >= len(snap.Result.Lines) {
		return rates.Rate{}, false
	}
	cost := snap.Result.Lines[orig].Current
	if cost.Rate == nil || !cost.RateDeduced {
		return rates.Rate{}, false
	}
	return *cost.Rate, true
}

func hasRate(rows []rates.Rate, rate rates.Rate) bool {
	for _, r := range rows {
		if r.Method == rate.Method && r.Installments == rate.Installments && r.Settlement == rate.Settlement {
			return true
		}
	}
	return false
}

func editablePesos(cents int64) string {
	if cents == 0 {
		return "0"
	}
	pesos := cents / 100
	frac := cents % 100
	text := fmt.Sprintf("%d", pesos)
	if frac != 0 {
		f := fmt.Sprintf("%02d", frac)
		text += "," + strings.TrimRight(f, "0")
	}
	return text
}
