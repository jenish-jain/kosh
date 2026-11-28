package models

import "testing"

func TestSnapshotSplitsNetWorthByClass(t *testing.T) {
	d := &Data{
		MF:        []MFRow{{Invested: 100, Current: 150}, {Invested: 50, Current: 40}},
		Stocks:    []Stock{{Qty: 2, AvgPrice: 10, LastPrice: 15}},
		Metals:    []Metal{{Grams: 1, BuyRate: 60, TodayPrice: 70}},
		Fixed:     []Fixed{{Principal: 200, CurrentValue: 220}},
		Insurance: []Insurance{{Paid: 30, Value: 35}},
		NPS:       []NPS{{Invested: 80, Units: 10, NAV: 9}},
		Loans:     []Loan{{Outstanding: 100}},
	}
	h := Snapshot(d, "Nov 26")
	want := History{
		Month: "Nov 26", MF: 190, Stocks: 30, Metals: 70, Fixed: 220, Insurance: 35, NPS: 90,
		Loans: 100, Invested: 150 + 20 + 60 + 200 + 30 + 80,
		Value: 190 + 30 + 70 + 220 + 35 + 90 - 100,
	}
	if h != want {
		t.Errorf("Snapshot = %+v\nwant      %+v", h, want)
	}
	if h.Value != NetWorthTotal(d) {
		t.Errorf("Snapshot value %v disagrees with NetWorthTotal %v", h.Value, NetWorthTotal(d))
	}
}
