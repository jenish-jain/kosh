package models

import (
	"math"
	"sort"
	"time"
)

// CashFlow is money moving in or out of a holding: negative = paid in,
// positive = taken out (or the holding's value today).
type CashFlow struct {
	When   time.Time
	Amount float64
}

// XIRR is the annual rate r at which the flows' present value is zero —
// the return an investor actually earned given when the money went in. ok
// is false when there's no answer: fewer than one outflow and one inflow,
// or flows that don't bracket a rate between -99% and +1000% a year.
func XIRR(flows []CashFlow) (rate float64, ok bool) {
	if len(flows) < 2 {
		return 0, false
	}
	fs := append([]CashFlow(nil), flows...)
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].When.Before(fs[j].When) })
	var pos, neg bool
	for _, f := range fs {
		pos = pos || f.Amount > 0
		neg = neg || f.Amount < 0
	}
	if !pos || !neg {
		return 0, false
	}
	t0 := fs[0].When
	years := func(t time.Time) float64 { return t.Sub(t0).Hours() / (24 * 365.25) }
	npv := func(r float64) float64 {
		s := 0.0
		for _, f := range fs {
			s += f.Amount / math.Pow(1+r, years(f.When))
		}
		return s
	}
	dnpv := func(r float64) float64 {
		s := 0.0
		for _, f := range fs {
			y := years(f.When)
			s -= y * f.Amount / math.Pow(1+r, y+1)
		}
		return s
	}

	// Newton from 10% usually lands in a few steps.
	r := 0.1
	for i := 0; i < 50; i++ {
		v, d := npv(r), dnpv(r)
		if d == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			break
		}
		next := r - v/d
		if next <= -0.99 || next > 10 || math.IsNaN(next) {
			break
		}
		if math.Abs(next-r) < 1e-9 {
			return next, true
		}
		r = next
	}

	// Fall back to bisection over a wide bracket.
	lo, hi := -0.99, 10.0
	flo, fhi := npv(lo), npv(hi)
	if math.IsNaN(flo) || math.IsNaN(fhi) || flo*fhi > 0 {
		return 0, false
	}
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		fm := npv(mid)
		if math.Abs(fm) < 1e-7 || hi-lo < 1e-10 {
			return mid, true
		}
		if flo*fm < 0 {
			hi = mid
		} else {
			lo, flo = mid, fm
		}
	}
	return (lo + hi) / 2, true
}
