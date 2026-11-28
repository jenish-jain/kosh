package models

import (
	"math"
	"sort"
	"strings"
	"time"
)

// InvestFacts is everything the investment advisor's prompt is allowed to
// know, computed here from the household's real data. The AI never sees raw
// sheets and never computes a number: it ranks and explains these.
type InvestFacts struct {
	Today        string
	NetWorth     float64
	Assets       map[string]float64 // current value by class: mf, stocks, fixed, nps, insurance, metals
	Loans        float64
	Members      []MemberFact
	Funds        []FundFact
	ClassReturns []ClassReturn // whole family
	Deposits     []DepositFact // every FD/RD; Matured and MaturingSoon pick from these
	Matured      []DepositFact
	MaturingSoon []DepositFact // within 90 days
	Overlaps     []OverlapFact // fund pairs sharing 30%+ of their stocks
	CapitalGains CapitalGainsRules
	Caveats      []string
}

type MemberFact struct {
	ID, Name string
	Slab     int // income-tax slab, %
}

type FundFact struct {
	Name, Member     string
	Kind             string // "equity" or "debt" (how it's taxed)
	Category         string // as entered (may be blank)
	Invested, Value  float64
	MonthlySIP       float64
	Annual, AfterTax *float64 // nil: under a year or no dates
	Simple           float64
	Years            float64
	Basis            string // dated | estimated | simple
	HasPortfolio     bool   // its monthly portfolio was imported (overlap known)
}

type DepositFact struct {
	Name, Member, Kind     string
	Principal, Value, Rate float64
	AfterTaxRate           *float64
	Matures                string
	DaysLeft               int // negative once matured
}

type OverlapFact struct {
	A, B             string
	Overlap          float64 // 0–1
	Common           int
	AmountA, AmountB float64
}

const (
	maturingSoonDays = 90
	overlapFactMin   = 0.30
)

// ComputeInvestFacts builds the advisor's facts. Returns must already be
// computed (d.Returns), as they are on every data read.
func ComputeInvestFacts(d *Data, now time.Time) InvestFacts {
	f := InvestFacts{Today: now.Format("2 January 2006"), Assets: map[string]float64{}, CapitalGains: capitalGainsFor(d)}
	for _, x := range d.MF {
		f.Assets["mf"] += x.Current
	}
	for _, x := range d.Stocks {
		f.Assets["stocks"] += x.Qty * x.LastPrice
	}
	for _, x := range d.Fixed {
		f.Assets["fixed"] += x.CurrentValue
	}
	for _, x := range d.NPS {
		f.Assets["nps"] += x.Units * x.NAV
	}
	for _, x := range d.Insurance {
		f.Assets["insurance"] += x.Value
	}
	for _, x := range d.Metals {
		f.Assets["metals"] += x.Grams * x.TodayPrice
	}
	for _, x := range d.Loans {
		f.Loans += x.Outstanding
	}
	f.NetWorth = NetWorthTotal(d)
	for _, m := range d.Members {
		f.Members = append(f.Members, MemberFact{ID: m.ID, Name: m.Name, Slab: m.Slab})
	}

	ret := map[string]HoldingReturn{}
	for _, r := range d.Returns {
		ret[r.Kind+"|"+r.ID] = r
	}
	for _, c := range d.ClassReturns {
		if c.Member == "" {
			f.ClassReturns = append(f.ClassReturns, c)
		}
	}
	sort.Slice(f.ClassReturns, func(i, j int) bool { return f.ClassReturns[i].Kind < f.ClassReturns[j].Kind })

	withPortfolio := map[string]bool{}
	for _, h := range d.FundHoldings {
		withPortfolio[normName(h.Fund)] = true
	}
	for _, m := range d.MF {
		if m.Current <= 0 && m.Invested <= 0 {
			continue
		}
		r := ret["mf|"+m.ID]
		kind := "equity"
		if mfTaxClass(m) == taxSlab {
			kind = "debt"
		}
		f.Funds = append(f.Funds, FundFact{
			Name: m.Name, Member: m.Member, Kind: kind, Category: m.Category,
			Invested: m.Invested, Value: m.Current, MonthlySIP: m.SIP,
			Annual: r.Annual, AfterTax: r.AnnualAfterTax, Simple: r.Simple, Years: r.Years, Basis: r.Basis,
			HasPortfolio: withPortfolio[normName(m.Name)],
		})
	}
	sort.SliceStable(f.Funds, func(i, j int) bool { return f.Funds[i].Value > f.Funds[j].Value })

	for _, x := range d.Fixed {
		r := ret["fixed|"+x.ID]
		dep := DepositFact{Name: x.Name, Member: x.Member, Kind: x.Kind, Principal: x.Principal, Value: x.CurrentValue,
			Rate: x.Rate, AfterTaxRate: r.AnnualAfterTax, Matures: x.Matures, DaysLeft: math.MaxInt32}
		if t, err := time.Parse("2006-01-02", x.Matures); err == nil {
			dep.DaysLeft = int(math.Floor(t.Sub(dayStart(now)).Hours() / 24))
		}
		f.Deposits = append(f.Deposits, dep)
		switch {
		case dep.DaysLeft < 0:
			f.Matured = append(f.Matured, dep)
		case dep.DaysLeft <= maturingSoonDays:
			f.MaturingSoon = append(f.MaturingSoon, dep)
		}
	}

	f.Overlaps = fundOverlaps(d)

	var estimated, noDates int
	for _, fund := range f.Funds {
		switch fund.Basis {
		case "estimated":
			estimated++
		case "simple":
			noDates++
		}
	}
	if estimated > 0 {
		f.Caveats = append(f.Caveats, "Fund returns marked 'estimated' are rebuilt from the SIP schedule, not actual debits; treat them as approximate.")
	}
	if noDates > 0 {
		f.Caveats = append(f.Caveats, "Some funds have no dates, so only their total gain is known, not an annual return.")
	}
	f.Caveats = append(f.Caveats,
		"No market data (index returns, category averages, current FD rates elsewhere) is available: compare holdings only with each other.",
		"After-tax figures assume selling today and ignore the ₹1.25L yearly equity LTCG exemption.")
	return f
}

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func normName(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

// fundOverlaps mirrors frontend overlap.js: for each pair of funds with an
// imported portfolio, the sum of the smaller weight of every stock both
// hold (equity and foreign sections, matched by ISIN).
func fundOverlaps(d *Data) []OverlapFact {
	amount := map[string]float64{}
	display := map[string]string{}
	for _, m := range d.MF {
		k := normName(m.Name)
		amount[k] += m.Current
		if display[k] == "" {
			display[k] = strings.TrimSpace(m.Name)
		}
	}
	type fund struct {
		key string
		w   map[string]float64
	}
	var funds []fund
	for _, h := range d.FundHoldings {
		k := normName(h.Fund)
		if amount[k] <= 0 {
			continue
		}
		w := map[string]float64{}
		for _, x := range h.Holdings {
			if x.Kind == "equity" || x.Kind == "foreign" {
				w[x.ISIN] += x.Weight
			}
		}
		if len(w) > 0 {
			funds = append(funds, fund{k, w})
		}
	}
	var out []OverlapFact
	for i := 0; i < len(funds); i++ {
		for j := i + 1; j < len(funds); j++ {
			var ov float64
			common := 0
			for isin, wa := range funds[i].w {
				if wb, ok := funds[j].w[isin]; ok {
					ov += math.Min(wa, wb)
					common++
				}
			}
			if ov >= overlapFactMin {
				out = append(out, OverlapFact{A: display[funds[i].key], B: display[funds[j].key], Overlap: ov, Common: common,
					AmountA: amount[funds[i].key], AmountB: amount[funds[j].key]})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Overlap > out[j].Overlap })
	return out
}
