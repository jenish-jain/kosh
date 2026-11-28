package models

import (
	"math"
	"regexp"
	"strings"
	"time"
)

// Returns per holding: the annual return each one has actually earned
// (XIRR over when the money went in), and what's left after the tax due if
// it were sold today. Mutual funds are rebuilt from the SIP schedule and
// lump sums and reconciled with the recorded invested amount, so a SIP
// that skipped a month only nudges the estimate — Kosh doesn't track
// individual debits.

// minAnnualYears is the youngest a holding can be and still get an annual
// figure: a year, give or take a week for how months fall (a SIP started
// "12 months ago" spans 358–365 days).
const minAnnualYears = 358.0 / 365.25

// HoldingReturn is one holding's return.
type HoldingReturn struct {
	Kind   string `json:"kind"` // mf | fixed | metals | nps | stocks
	ID     string `json:"id"`
	Member string `json:"member"`
	// Annual is the XIRR, nil when the holding is under a year old (an
	// annualised figure from a few months misleads) or has no dates.
	Annual *float64 `json:"annual,omitempty"`
	// AnnualAfterTax is Annual with the tax due on selling today taken
	// off the final value; nil when Annual is, or tax can't be estimated.
	AnnualAfterTax *float64 `json:"annual_after_tax,omitempty"`
	Simple         float64  `json:"simple"`                     // (value − invested) / invested
	SimpleAfterTax *float64 `json:"simple_after_tax,omitempty"` // same, net of that tax
	Years          float64  `json:"years"`                      // since the first money went in; 0 if unknown
	// Basis says how far to trust Annual: "dated" (flows match what's
	// invested), "estimated" (reconciled or assumed — shown with ≈), or
	// "simple" (no dates; only Simple is meaningful).
	Basis string `json:"basis"`
	Note  string `json:"note,omitempty"`
}

// ClassReturn is the combined return of all of one member's (or the whole
// family's, Member == "") holdings in a class, over all their flows.
type ClassReturn struct {
	Kind           string   `json:"kind"`
	Member         string   `json:"member"`
	Annual         *float64 `json:"annual,omitempty"`
	AnnualAfterTax *float64 `json:"annual_after_tax,omitempty"`
}

// CapitalGainsRules are the rates used for the after-tax figures. Zero
// fields fall back to DefaultCapitalGains; a TaxRules row can override
// them via "capitalGains" when a Budget changes them.
type CapitalGainsRules struct {
	EquitySTCG     float64 `json:"equitySTCG"`     // equity funds held under EquityLTMonths
	EquityLTCG     float64 `json:"equityLTCG"`     // … held longer
	EquityLTMonths int     `json:"equityLTMonths"` // 12
	GoldLTCG       float64 `json:"goldLTCG"`       // gold held over GoldLTMonths; under that, slab rate
	GoldLTMonths   int     `json:"goldLTMonths"`   // 24
	Cess           float64 `json:"cess"`           // health & education cess on the tax
}

// DefaultCapitalGains are the rates from the July 2024 Budget.
var DefaultCapitalGains = CapitalGainsRules{
	EquitySTCG: 0.20, EquityLTCG: 0.125, EquityLTMonths: 12,
	GoldLTCG: 0.125, GoldLTMonths: 24, Cess: 0.04,
}

func (c CapitalGainsRules) withDefaults() CapitalGainsRules {
	d := DefaultCapitalGains
	if c.EquitySTCG > 0 {
		d.EquitySTCG = c.EquitySTCG
	}
	if c.EquityLTCG > 0 {
		d.EquityLTCG = c.EquityLTCG
	}
	if c.EquityLTMonths > 0 {
		d.EquityLTMonths = c.EquityLTMonths
	}
	if c.GoldLTCG > 0 {
		d.GoldLTCG = c.GoldLTCG
	}
	if c.GoldLTMonths > 0 {
		d.GoldLTMonths = c.GoldLTMonths
	}
	if c.Cess > 0 {
		d.Cess = c.Cess
	}
	return d
}

// capitalGainsFor picks the override from the active new-regime rules, if any.
func capitalGainsFor(d *Data) CapitalGainsRules {
	for _, rs := range d.TaxRules {
		if rs.Status != "active" {
			continue
		}
		if r, err := rs.ParseRules(); err == nil && r.CapitalGains != nil {
			return r.CapitalGains.withDefaults()
		}
	}
	return DefaultCapitalGains
}

// how a holding's gains are taxed
type taxClass int

const (
	taxEquity taxClass = iota // equity mutual funds
	taxSlab                   // debt funds, FD/RD interest: at the slab rate
	taxGold                   // physical gold & silver
	taxNone                   // not estimated (NPS, stocks without dates)
)

var debtFundName = regexp.MustCompile(`(?i)\b(overnight|liquid|gilt|debt|money market|bond|duration|credit risk|banking & psu|banking and psu|corporate bond|floater)\b`)

func mfTaxClass(m MFRow) taxClass {
	if strings.EqualFold(strings.TrimSpace(m.Category), "debt") || debtFundName.MatchString(m.Name) {
		return taxSlab
	}
	return taxEquity
}

// ComputeReturns works out every holding's return as of now, and the
// combined return per class, per member and for the family.
func ComputeReturns(d *Data, now time.Time) ([]HoldingReturn, []ClassReturn) {
	cg := capitalGainsFor(d)
	slab := map[string]float64{}
	for _, m := range d.Members {
		slab[m.ID] = float64(m.Slab) / 100
	}
	slabOf := func(member string) float64 {
		if s, ok := slab[member]; ok && s > 0 {
			return s
		}
		return 0.30 // unknown: assume the top slab rather than flatter the figure
	}

	var out []HoldingReturn
	type pool struct {
		flows, after []CashFlow
	}
	pools := map[[2]string]*pool{}
	addPool := func(kind, member string, flows []CashFlow, value, valueAfter float64) {
		for _, key := range [][2]string{{kind, member}, {kind, ""}} {
			p := pools[key]
			if p == nil {
				p = &pool{}
				pools[key] = p
			}
			p.flows = append(p.flows, flows...)
			p.flows = append(p.flows, CashFlow{now, value})
			p.after = append(p.after, flows...)
			p.after = append(p.after, CashFlow{now, valueAfter})
		}
	}

	finish := func(r HoldingReturn, flows []CashFlow, invested, value float64, tc taxClass, member string) {
		if invested > 0 {
			r.Simple = (value - invested) / invested
		}
		tax := 0.0
		taxKnown := tc != taxNone
		if taxKnown && value > invested && invested > 0 {
			tax = taxDue(tc, flows, value, invested, slabOf(member), cg, now)
		}
		if taxKnown && invested > 0 {
			s := (value - tax - invested) / invested
			r.SimpleAfterTax = &s
		}
		if len(flows) > 0 && value > 0 && r.Basis != "simple" {
			first := flows[0].When
			for _, f := range flows {
				if f.When.Before(first) {
					first = f.When
				}
			}
			r.Years = now.Sub(first).Hours() / (24 * 365.25)
			if r.Years >= minAnnualYears {
				if x, ok := XIRR(append(append([]CashFlow(nil), flows...), CashFlow{now, value})); ok {
					r.Annual = &x
					if taxKnown {
						if xa, ok := XIRR(append(append([]CashFlow(nil), flows...), CashFlow{now, value - tax})); ok {
							r.AnnualAfterTax = &xa
						}
					}
				}
			}
			addPool(r.Kind, member, flows, value, value-tax)
		}
		out = append(out, r)
	}

	for _, m := range d.MF {
		flows, basis, note := mfFlows(d, m, now)
		finish(HoldingReturn{Kind: "mf", ID: m.ID, Member: m.Member, Basis: basis, Note: note}, flows, m.Invested, m.Current, mfTaxClass(m), m.Member)
	}
	for _, f := range d.Fixed {
		flows := fixedFlows(f, now)
		r := HoldingReturn{Kind: "fixed", ID: f.ID, Member: f.Member, Basis: "dated"}
		invested := f.Principal
		if len(flows) == 0 {
			r.Basis = "simple"
		} else {
			invested = -sumFlows(flows)
		}
		finish(r, flows, invested, f.CurrentValue, taxSlab, f.Member)
	}
	for _, m := range d.Metals {
		cost := m.Grams * m.BuyRate
		r := HoldingReturn{Kind: "metals", ID: m.ID, Member: m.Member, Basis: "simple"}
		var flows []CashFlow
		if t, err := time.Parse("2006-01-02", m.DatePurchased); err == nil && cost > 0 {
			flows = []CashFlow{{t, -cost}}
			r.Basis = "dated"
		}
		finish(r, flows, cost, m.Grams*m.TodayPrice, taxGold, m.Member)
	}
	for _, n := range d.NPS {
		finish(HoldingReturn{Kind: "nps", ID: n.ID, Member: n.Member, Basis: "simple",
			Note: "No contribution dates, so this is the total gain. Tax depends on how it's withdrawn at 60."},
			nil, n.Invested, n.Units*n.NAV, taxNone, n.Member)
	}
	for _, s := range d.Stocks {
		finish(HoldingReturn{Kind: "stocks", ID: s.ID, Member: s.Member, Basis: "simple",
			Note: "No purchase dates, so this is the total gain since buying."},
			nil, s.Qty*s.AvgPrice, s.Qty*s.LastPrice, taxNone, s.Member)
	}

	var classes []ClassReturn
	for key, p := range pools {
		c := ClassReturn{Kind: key[0], Member: key[1]}
		if spanYears(p.flows, now) >= minAnnualYears {
			if x, ok := XIRR(p.flows); ok {
				c.Annual = &x
			}
			if x, ok := XIRR(p.after); ok {
				c.AnnualAfterTax = &x
			}
		}
		classes = append(classes, c)
	}
	return out, classes
}

func sumFlows(fs []CashFlow) float64 {
	s := 0.0
	for _, f := range fs {
		s += f.Amount
	}
	return s
}

func spanYears(fs []CashFlow, now time.Time) float64 {
	if len(fs) == 0 {
		return 0
	}
	first := fs[0].When
	for _, f := range fs {
		if f.When.Before(first) {
			first = f.When
		}
	}
	return now.Sub(first).Hours() / (24 * 365.25)
}

// monthlyFrom lists the instalment dates of a monthly SIP: from start (on
// `day` of each month, or start's own day if day is 0) up to now.
func monthlyFrom(start time.Time, day int, now time.Time) []time.Time {
	if day < 1 || day > 28 {
		day = start.Day()
		if day > 28 {
			day = 28
		}
	}
	t := time.Date(start.Year(), start.Month(), day, 0, 0, 0, 0, time.UTC)
	if t.Before(start) {
		t = t.AddDate(0, 1, 0)
	}
	var out []time.Time
	for !t.After(now) && len(out) < 600 {
		out = append(out, t)
		t = t.AddDate(0, 1, 0)
	}
	return out
}

// mfFlows rebuilds a fund's purchases from its SIPs and lump sums, then
// reconciles them with the recorded invested amount, which is the truth:
// within 3% they're used as they are; more than invested (a paused SIP,
// skipped months) scales them down; less (money from before the records)
// dates the rest to the earliest record. With no dated records but a
// monthly SIP amount, it assumes that SIP ran monthly until today.
func mfFlows(d *Data, m MFRow, now time.Time) ([]CashFlow, string, string) {
	if m.Invested <= 0 || m.Current <= 0 {
		return nil, "simple", ""
	}
	same := func(member, fund string) bool {
		return (member == "" || m.Member == "" || member == m.Member) && fuzzyMatch(fund, m.Name)
	}
	var flows []CashFlow
	for _, s := range d.SIPs {
		if s.Amount <= 0 || !same(s.Member, s.Fund) {
			continue
		}
		start, err := time.Parse("2006-01-02", s.StartDate)
		if err != nil {
			continue
		}
		for _, t := range monthlyFrom(start, s.Day, now) {
			flows = append(flows, CashFlow{t, -s.Amount})
		}
	}
	for _, l := range d.Lumpsums {
		if l.Amount <= 0 || !same(l.Member, l.Fund) {
			continue
		}
		if t, err := time.Parse("2006-01-02", l.Date); err == nil && !t.After(now) {
			flows = append(flows, CashFlow{t, -l.Amount})
		}
	}

	if len(flows) == 0 {
		if m.SIP <= 0 {
			return nil, "simple", "No SIP or lump-sum dates for this fund, so this is the total gain."
		}
		n := int(math.Round(m.Invested / m.SIP))
		if n < 1 {
			n = 1
		}
		if n > 360 {
			n = 360
		}
		each := m.Invested / float64(n)
		first := now.AddDate(0, -n, 0)
		for i := 0; i < n; i++ {
			flows = append(flows, CashFlow{first.AddDate(0, i, 0), -each})
		}
		return flows, "estimated", "Assumes the monthly SIP ran until the invested amount was reached."
	}

	total := -sumFlows(flows)
	switch {
	case math.Abs(total-m.Invested) <= 0.03*m.Invested:
		return flows, "dated", ""
	case total > m.Invested:
		k := m.Invested / total
		for i := range flows {
			flows[i].Amount *= k
		}
		return flows, "estimated", "The SIP schedule adds up to more than invested (paused or skipped months), so it's scaled down."
	default:
		earliest := flows[0].When
		for _, f := range flows {
			if f.When.Before(earliest) {
				earliest = f.When
			}
		}
		flows = append(flows, CashFlow{earliest, -(m.Invested - total)})
		return flows, "estimated", "Some of the invested amount predates the recorded SIPs and lump sums, so it's dated to the earliest one."
	}
}

// fixedFlows: an FD is one deposit on the day it opened; an RD a monthly
// instalment from opening, up to maturity.
func fixedFlows(f Fixed, now time.Time) []CashFlow {
	opened, err := time.Parse("2006-01-02", f.Opened)
	if err != nil || opened.After(now) {
		return nil
	}
	if f.Kind == "RD" && f.Monthly > 0 {
		// As many instalments as RDCurrentValue credits: one a month from
		// opening, up to the tenure (opened → matures), none after.
		tenure := MonthsBetween(f.Opened, f.Matures)
		var flows []CashFlow
		for i, t := range monthlyFrom(opened, opened.Day(), now) {
			if tenure > 0 && i >= tenure {
				break
			}
			flows = append(flows, CashFlow{t, -f.Monthly})
		}
		return flows
	}
	if f.Principal <= 0 {
		return nil
	}
	return []CashFlow{{opened, -f.Principal}}
}

// taxDue estimates the tax on selling today. Equity and gold split the gain
// across purchases (each grown at the holding's own rate, then scaled to
// the real total gain) so recent SIP instalments are taxed short-term and
// older ones long-term. The ₹1.25L yearly equity LTCG exemption isn't
// applied: it's shared across everything a person sells in a year.
func taxDue(tc taxClass, flows []CashFlow, value, invested, slab float64, cg CapitalGainsRules, now time.Time) float64 {
	gain := value - invested
	if gain <= 0 {
		return 0
	}
	cess := 1 + cg.Cess
	if tc == taxSlab {
		return gain * slab * cess
	}
	ltRate, stRate, ltMonths := cg.EquityLTCG, cg.EquitySTCG, cg.EquityLTMonths
	if tc == taxGold {
		ltRate, stRate, ltMonths = cg.GoldLTCG, slab, cg.GoldLTMonths
	}
	if len(flows) == 0 {
		return gain * stRate * cess // no dates: assume short-term
	}
	r, ok := XIRR(append(append([]CashFlow(nil), flows...), CashFlow{now, value}))
	if !ok {
		r = 0
	}
	var lt, st float64
	for _, f := range flows {
		if f.Amount >= 0 {
			continue
		}
		y := now.Sub(f.When).Hours() / (24 * 365.25)
		g := -f.Amount * (math.Pow(1+r, y) - 1)
		if !f.When.After(now.AddDate(0, -ltMonths, 0)) {
			lt += g
		} else {
			st += g
		}
	}
	if lt+st <= 0 {
		return gain * stRate * cess
	}
	k := gain / (lt + st)
	return (lt*k*ltRate + st*k*stRate) * cess
}
