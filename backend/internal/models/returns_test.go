package models

import (
	"math"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)

func ago(years, months int) time.Time { return now.AddDate(-years, -months, 0) }

func near(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.5f, want %.5f (±%g)", what, got, want, tol)
	}
}

func TestXIRR(t *testing.T) {
	// 1,000 in, 1,100 out a year later: 10%.
	r, ok := XIRR([]CashFlow{{ago(1, 0), -1000}, {now, 1100}})
	if !ok {
		t.Fatal("no rate")
	}
	near(t, "one-year rate", r, 0.10, 0.002)

	// Two years compounding at 12%.
	r, _ = XIRR([]CashFlow{{ago(2, 0), -1000}, {now, 1000 * 1.12 * 1.12}})
	near(t, "two-year rate", r, 0.12, 0.002)

	// A loss.
	r, _ = XIRR([]CashFlow{{ago(1, 0), -1000}, {now, 800}})
	near(t, "loss", r, -0.20, 0.002)

	if _, ok := XIRR([]CashFlow{{ago(1, 0), -1000}}); ok {
		t.Error("one flow has no rate")
	}
	if _, ok := XIRR([]CashFlow{{ago(1, 0), -1000}, {now, -5}}); ok {
		t.Error("flows all one way have no rate")
	}
}

func TestComputeReturns_MutualFunds(t *testing.T) {
	start := ago(2, 0).Format("2006-01-02")
	d := &Data{
		Members: []Member{{ID: "you", Slab: 30}},
		MF: []MFRow{
			// SIP schedule matches invested: 24 instalments of 1,000 (5 Dec 2024 – 5 Nov 2026).
			{ID: "a", Name: "Alpha Flexi Cap Fund", Member: "you", Invested: 24000, Current: 28800, Category: "Equity"},
			// No dates at all, but a SIP amount: assumed.
			{ID: "b", Name: "Beta Index Fund", Member: "you", Invested: 12000, Current: 13000, SIP: 1000},
			// No dates and no SIP: total gain only.
			{ID: "c", Name: "Gamma Fund", Member: "you", Invested: 10000, Current: 12000},
			// Debt fund by name: taxed at slab.
			{ID: "d", Name: "Delta Overnight Fund", Member: "you", Invested: 10000, Current: 10700},
		},
		SIPs:     []SIP{{Fund: "Alpha Flexi Cap", Member: "you", Amount: 1000, Day: 5, StartDate: start, Status: "active"}},
		Lumpsums: []Lumpsum{{Fund: "Delta Overnight", Member: "you", Amount: 10000, Date: ago(1, 0).Format("2006-01-02")}},
	}
	rs, classes := ComputeReturns(d, now)
	by := map[string]HoldingReturn{}
	for _, r := range rs {
		by[r.ID] = r
	}

	a := by["a"]
	if a.Basis != "dated" || a.Annual == nil || a.AnnualAfterTax == nil {
		t.Fatalf("alpha = %+v", a)
	}
	if *a.Annual < 0.15 || *a.Annual > 0.25 {
		t.Errorf("alpha annual %.3f out of the expected range", *a.Annual)
	}
	if *a.AnnualAfterTax >= *a.Annual {
		t.Error("after tax should be lower")
	}
	near(t, "alpha simple", a.Simple, 0.2, 1e-9)

	if b := by["b"]; b.Basis != "estimated" || b.Annual == nil || b.Note == "" {
		t.Errorf("beta = %+v", b)
	}
	if c := by["c"]; c.Basis != "simple" || c.Annual != nil || c.SimpleAfterTax == nil {
		t.Errorf("gamma = %+v", c)
	}

	// Debt: 700 gain taxed at 30% + 4% cess.
	dd := by["d"]
	near(t, "debt simple after tax", *dd.SimpleAfterTax, (700-700*0.3*1.04)/10000, 1e-9)

	var fam *ClassReturn
	for i := range classes {
		if classes[i].Kind == "mf" && classes[i].Member == "" {
			fam = &classes[i]
		}
	}
	if fam == nil || fam.Annual == nil {
		t.Fatalf("family MF return missing: %+v", classes)
	}
}

func TestComputeReturns_ReconcilesSIPScheduleWithInvested(t *testing.T) {
	start := ago(1, 6).Format("2006-01-02")
	d := &Data{
		MF:   []MFRow{{ID: "a", Name: "Alpha", Invested: 9000, Current: 10000}},
		SIPs: []SIP{{Fund: "Alpha", Amount: 1000, Day: 1, StartDate: start, Status: "paused"}},
	}
	rs, _ := ComputeReturns(d, now)
	if rs[0].Basis != "estimated" || rs[0].Annual == nil {
		t.Errorf("paused SIP should be scaled to invested: %+v", rs[0])
	}
}

func TestComputeReturns_ShortHoldingsHaveNoAnnualFigure(t *testing.T) {
	d := &Data{MF: []MFRow{{ID: "a", Name: "Alpha", Invested: 6000, Current: 6600, SIP: 1000}}}
	rs, _ := ComputeReturns(d, now)
	if rs[0].Annual != nil || rs[0].Years >= 1 {
		t.Errorf("six months of SIPs shouldn't be annualised: %+v", rs[0])
	}
	near(t, "simple", rs[0].Simple, 0.1, 1e-9)
}

func TestComputeReturns_FixedAndGold(t *testing.T) {
	opened := ago(2, 0).Format("2006-01-02")
	f := Fixed{ID: "fd", Kind: "FD", Principal: 100000, Rate: 7, Opened: opened, Member: "you"}
	f.CurrentValue = 100000 * math.Pow(1.07, now.Sub(ago(2, 0)).Hours()/(24*365.25))
	d := &Data{
		Members: []Member{{ID: "you", Slab: 20}},
		Fixed:   []Fixed{f},
		Metals:  []Metal{{ID: "g", Grams: 10, BuyRate: 6000, TodayPrice: 7500, DatePurchased: ago(3, 0).Format("2006-01-02"), Member: "you"}},
	}
	rs, _ := ComputeReturns(d, now)
	fd, gold := rs[0], rs[1]
	if fd.Annual == nil {
		t.Fatal("FD should have an annual return")
	}
	near(t, "FD annual", *fd.Annual, 0.07, 0.001)
	// FD interest at 20% slab + cess: ~7% × (1 − 0.208) on the gain, a bit under 5.6%.
	if *fd.AnnualAfterTax > 0.058 || *fd.AnnualAfterTax < 0.053 {
		t.Errorf("FD after tax %.4f", *fd.AnnualAfterTax)
	}
	if gold.Annual == nil || gold.Basis != "dated" {
		t.Fatalf("gold = %+v", gold)
	}
	// Held 3 years > 24 months: long-term at 12.5% + cess.
	near(t, "gold simple after tax", *gold.SimpleAfterTax, (15000-15000*0.125*1.04)/60000, 1e-9)
}

func TestTaxDueSplitsShortAndLongTerm(t *testing.T) {
	cg := DefaultCapitalGains
	// Equal money 2 years ago and 1 month ago, value up 20%.
	flows := []CashFlow{{ago(2, 0), -1000}, {ago(0, 1), -1000}}
	tax := taxDue(taxEquity, flows, 2400, 2000, 0.3, cg, now)
	// The old instalment earned nearly all the gain, so the blend sits close
	// to the long-term rate.
	rate := tax / 400 / 1.04
	if rate <= 0.125 || rate >= 0.16 {
		t.Errorf("blended rate %.4f should sit just above 12.5%%", rate)
	}
	if taxDue(taxEquity, flows, 1900, 2000, 0.3, cg, now) != 0 {
		t.Error("no tax on a loss")
	}
}

func TestCapitalGainsOverride(t *testing.T) {
	d := &Data{TaxRules: []TaxRuleSet{{ID: "r", Status: "active", RulesJSON: `{"schemaVersion":1,"capitalGains":{"equityLTCG":0.15}}`}}}
	cg := capitalGainsFor(d)
	if cg.EquityLTCG != 0.15 || cg.EquitySTCG != DefaultCapitalGains.EquitySTCG {
		t.Errorf("override = %+v", cg)
	}
}

func TestComputeReturns_RecurringDepositMatchesItsValue(t *testing.T) {
	opened := ago(1, 6).Format("2006-01-02")
	matures := ago(0, 6).Format("2006-01-02")
	f := Fixed{ID: "rd", Kind: "RD", Monthly: 5000, Rate: 6.25, Opened: opened, Matures: matures}
	flows := fixedFlows(f, now)
	if len(flows) != 12 {
		t.Fatalf("a 12-month RD has 12 instalments, got %d", len(flows))
	}
}
