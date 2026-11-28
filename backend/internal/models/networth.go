package models

// NetWorthTotal sums current asset values minus outstanding loan balances —
// mirrors netWorth() in frontend/src/data/helpers.js (assets − liabilities).
func NetWorthTotal(d *Data) float64 {
	var total float64
	for _, x := range d.MF {
		total += x.Current
	}
	for _, x := range d.Stocks {
		total += x.Qty * x.LastPrice
	}
	for _, x := range d.Metals {
		total += x.Grams * x.TodayPrice
	}
	for _, x := range d.Fixed {
		total += x.CurrentValue
	}
	for _, x := range d.Insurance {
		total += x.Value
	}
	for _, x := range d.NPS {
		total += x.Units * x.NAV
	}
	for _, x := range d.Loans {
		total -= x.Outstanding
	}
	return total
}

// Snapshot is this month's History row: net worth split by asset class,
// plus what those assets cost, so the trend can tell growth from money put
// in. Class values mirror classTotals() in frontend/src/data/aggregate.js.
func Snapshot(d *Data, month string) History {
	h := History{Month: month}
	for _, x := range d.MF {
		h.MF += x.Current
		h.Invested += x.Invested
	}
	for _, x := range d.Stocks {
		h.Stocks += x.Qty * x.LastPrice
		h.Invested += x.Qty * x.AvgPrice
	}
	for _, x := range d.Metals {
		h.Metals += x.Grams * x.TodayPrice
		h.Invested += x.Grams * x.BuyRate
	}
	for _, x := range d.Fixed {
		h.Fixed += x.CurrentValue
		h.Invested += x.Principal
	}
	for _, x := range d.Insurance {
		h.Insurance += x.Value
		h.Invested += x.Paid
	}
	for _, x := range d.NPS {
		h.NPS += x.Units * x.NAV
		h.Invested += x.Invested
	}
	for _, x := range d.Loans {
		h.Loans += x.Outstanding
	}
	h.Value = h.MF + h.Stocks + h.Metals + h.Fixed + h.Insurance + h.NPS - h.Loans
	return h
}
