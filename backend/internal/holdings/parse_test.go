package holdings

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"kosh/internal/models"
)

// --- fixture builder: a real .xlsx (zip of XML parts) from string grids ---

type fixtureSheet struct {
	name string
	rows [][]string
}

// buildXLSX writes sheets as a workbook. Numeric-looking cells become
// numbers; text goes to sharedStrings when shared is true, else inline.
func buildXLSX(t *testing.T, shared bool, sheets ...fixtureSheet) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	put := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	var sst []string
	sstIdx := map[string]int{}

	var wb, rels strings.Builder
	wb.WriteString(`<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	rels.WriteString(`<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i, s := range sheets {
		fmt.Fprintf(&wb, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, esc(s.name), i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)

		var ws strings.Builder
		ws.WriteString(`<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
		for ri, row := range s.rows {
			if len(row) == 0 {
				continue // leave a gap, like real sheets do
			}
			fmt.Fprintf(&ws, `<row r="%d">`, ri+1)
			for ci, v := range row {
				if v == "" {
					continue
				}
				ref := fmt.Sprintf("%c%d", 'A'+ci, ri+1)
				if isNum(v) {
					fmt.Fprintf(&ws, `<c r="%s"><v>%s</v></c>`, ref, v)
				} else if shared {
					idx, ok := sstIdx[v]
					if !ok {
						idx = len(sst)
						sst = append(sst, v)
						sstIdx[v] = idx
					}
					fmt.Fprintf(&ws, `<c r="%s" t="s"><v>%d</v></c>`, ref, idx)
				} else {
					fmt.Fprintf(&ws, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, esc(v))
				}
			}
			ws.WriteString(`</row>`)
		}
		ws.WriteString(`</sheetData></worksheet>`)
		put(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), ws.String())
	}
	wb.WriteString(`</sheets></workbook>`)
	rels.WriteString(`</Relationships>`)
	put("xl/workbook.xml", wb.String())
	put("xl/_rels/workbook.xml.rels", rels.String())
	if shared {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
		for _, s := range sst {
			fmt.Fprintf(&b, `<si><t>%s</t></si>`, esc(s))
		}
		b.WriteString(`</sst>`)
		put("xl/sharedStrings.xml", b.String())
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func esc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func isNum(s string) bool {
	_, err := parseWeight(s)
	return err == nil && !strings.ContainsAny(s, "%-/ ") && s != ""
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func find(hs []models.Holding, isin, kind string) *models.Holding {
	for i := range hs {
		if hs[i].ISIN == isin && hs[i].Kind == kind {
			return &hs[i]
		}
	}
	return nil
}

// --- layouts modelled on real AMC files ---

// One scheme per file; a code column before the name; weights as fractions;
// sections for arbitrage, REITs, foreign stocks and money market.
func ppfasLike() fixtureSheet {
	return fixtureSheet{name: "PPFCF", rows: [][]string{
		{"Parag Parikh Flexi Cap Fund (An open-ended dynamic equity scheme)"},
		nil,
		{"Monthly Portfolio Statement as on October 31, 2026"},
		{"", "Name of the Instrument", "ISIN", "Industry / Rating", "Quantity", "Market/Fair Value (Rs. in Lakhs)", "% to Net Assets"},
		{"Equity & Equity related"},
		{"(a) Listed / awaiting listing on Stock Exchanges"},
		{"HDFB03", "HDFC Bank Limited", "INE040A01034", "Banks", "100", "1000", "0.07"},
		{"ITCL02", "ITC Limited", "INE154A01025", "Diversified FMCG", "100", "1000", "0.05"},
		{"Sub Total", "", "", "", "", "2000", "0.12"},
		{"Arbitrage"},
		{"ITCL02", "ITC Limited", "INE154A01025", "Diversified FMCG", "10", "10", "0.01"},
		{"(b) Reits"},
		{"EMBR01", "Embassy Office Parks REIT", "INE041025011", "Realty", "1", "1", "0.02"},
		{"Equity & Equity related Foreign Investments"},
		{"29798540USD", "Alphabet Inc A", "US02079K3059", "Software", "1", "1", "0.03"},
		{"Money Market Instruments"},
		{"Certificate of Deposit"},
		{"CD01", "Some Bank CD", "INE000A16XX1", "CRISIL A1+", "1", "1", "0.70"},
		{"Total", "", "", "", "", "", "0.98"},
	}}
}

func TestParse_OneSchemePerFile(t *testing.T) {
	for _, shared := range []bool{true, false} {
		p, err := Parse(buildXLSX(t, shared, ppfasLike()), "Parag Parikh Flexi Cap Fund Direct Growth")
		if err != nil {
			t.Fatal(err)
		}
		if p.Title != "Parag Parikh Flexi Cap Fund" || !p.Matched || p.AsOf != "2026-10-31" {
			t.Errorf("title/match/date = %q %v %q", p.Title, p.Matched, p.AsOf)
		}
		if h := find(p.Holdings, "INE040A01034", KindEquity); h == nil || !near(h.Weight, 0.07) || h.Sector != "Banks" {
			t.Errorf("HDFC Bank = %+v", h)
		}
		// Same stock in the equity and arbitrage sections stays separate.
		if find(p.Holdings, "INE154A01025", KindEquity) == nil || find(p.Holdings, "INE154A01025", KindHedged) == nil {
			t.Error("ITC should appear as equity and as hedged")
		}
		if find(p.Holdings, "INE041025011", KindREIT) == nil || find(p.Holdings, "US02079K3059", KindForeign) == nil {
			t.Error("REIT / foreign sections not recognised")
		}
		if len(p.Holdings) != 5 {
			t.Errorf("kept %d holdings, want 5 (debt dropped)", len(p.Holdings))
		}
		if !near(p.Totals["other"], 0.70) || !near(p.Totals[KindEquity], 0.12) {
			t.Errorf("totals = %v", p.Totals)
		}
		if p.Holdings[0].ISIN != "INE040A01034" {
			t.Errorf("holdings not sorted by weight: first is %s", p.Holdings[0].Name)
		}
	}
}

// One workbook, a sheet per scheme plus an index; ISIN after industry;
// weights as percentages; dd-mm-yy date.
func tataLike() []fixtureSheet {
	scheme := func(code, title string, rows ...[]string) fixtureSheet {
		grid := [][]string{
			{"Index", title},
			nil,
			{"", title + " (An open-ended equity scheme)"},
			{"", "This product is suitable for investors who are seeking"},
			{"", "Portfolio as on 31-10-26"},
			{"", "NAME OF THE INSTRUMENT", "YIELD ( IN % )", "INDUSTRY", "ISIN CODE", "QUANTITY", "MKT VAL(Rs. Lacs)", "% to NAV"},
			{"", "EQUITY & EQUITY RELATED"},
		}
		return fixtureSheet{name: code, rows: append(grid, rows...)}
	}
	return []fixtureSheet{
		{name: "Index", rows: [][]string{{"Scheme", "Sheet"}, {"Tata India Pharma & Healthcare Fund", "TIPHF"}}},
		scheme("TLCF", "TATA LARGE CAP FUND",
			[]string{"", "HDFC BANK LTD", "NA", "Banks", "INE040A01034", "1", "1", "60"},
			[]string{"", "TREPS", "", "", "", "", "", "40"}),
		scheme("TIPHF", "TATA INDIA PHARMA & HEALTHCARE FUND",
			[]string{"", "SUN PHARMACEUTICAL INDUSTRIES LTD", "NA", "Pharmaceuticals & Biotechnology", "INE044A01036", "1", "1", "7.89"},
			[]string{"", "DIVI LABORATORIES LTD", "NA", "Pharmaceuticals & Biotechnology", "INE361B01024", "1", "1", "92.11"}),
	}
}

func TestParse_PicksSchemeSheetAndScalesPercent(t *testing.T) {
	p, err := Parse(buildXLSX(t, true, tataLike()...), "Tata India Pharma & Healthcare Fund Direct Growth")
	if err != nil {
		t.Fatal(err)
	}
	if p.Sheet != "TIPHF" || p.AsOf != "2026-10-31" {
		t.Errorf("sheet/date = %q %q", p.Sheet, p.AsOf)
	}
	if h := find(p.Holdings, "INE044A01036", KindEquity); h == nil || !near(h.Weight, 0.0789) {
		t.Errorf("Sun Pharma = %+v (percent should become fraction)", h)
	}
}

func TestParse_PrefersClosestTitle(t *testing.T) {
	sheet := func(code, title string) fixtureSheet {
		return fixtureSheet{name: code, rows: [][]string{
			{code, title + " (An Open Ended Equity Scheme Investing In Large Cap Stocks)"},
			{"", "Monthly Portfolio Statement as on October 31, 2026"},
			nil,
			{"", "ISIN", "Name of the Instrument", "Industry / Rating", "Quantity", "Market Value", "% to NAV"},
			{"", "", "Equity & Equity related"},
			{"IBCL05", "INE090A01021", "ICICI Bank Limited", "Banks", "1", "1", "1"},
		}}
	}
	wb := buildXLSX(t, true,
		sheet("VI", "NIPPON INDIA VISION LARGE & MID CAP FUND"),
		sheet("EA", "NIPPON INDIA LARGE CAP FUND"),
		sheet("FC", "NIPPON INDIA FLEXI CAP FUND"),
	)
	p, err := Parse(wb, "Nippon India Large Cap Fund Direct Growth")
	if err != nil {
		t.Fatal(err)
	}
	if p.Sheet != "EA" {
		t.Errorf("picked sheet %q, want EA", p.Sheet)
	}
	if _, err := Parse(wb, "Axis Focused Fund"); err == nil {
		t.Error("a scheme that isn't in the workbook should be an error")
	}
	if _, err := Parse(wb, ""); err == nil {
		t.Error("a multi-scheme workbook with no scheme name should be an error")
	}
}

// Separate RATING and INDUSTRY columns; the industry is the sector.
func TestParse_IndustryOverRating(t *testing.T) {
	wb := buildXLSX(t, false, fixtureSheet{name: "quant_Small_Cap_Fund", rows: [][]string{
		{"", "", "quant Mutual Fund"},
		{"", "", "quant Small Cap Fund"},
		{"", "", "MONTHLY PORTFOLIO STATEMENT AS ON 30 Oct 2026"},
		{"SR", "ISIN", "NAME OF THE INSTRUMENT", "RATING", "INDUSTRY", "QUANTITY", "MARKET VALUE(Rs.in Lakhs)", "% to NAV", "YTM"},
		{"", "", "EQUITY & EQUITY RELATED"},
		{"1", "INE548A01028", "HFCL Limited", "N.A.", "Telecom - Services", "1", "1", "60", "-"},
		{"2", "INE976G01028", "RBL Bank Limited", "N.A.", "Banks", "1", "1", "40", "-"},
	}})
	p, err := Parse(wb, "quant Small Cap Fund")
	if err != nil {
		t.Fatal(err)
	}
	if h := find(p.Holdings, "INE548A01028", KindEquity); h == nil || h.Sector != "Telecom - Services" || !near(h.Weight, 0.6) {
		t.Errorf("HFCL = %+v", h)
	}
	if p.Title != "quant Small Cap Fund" || p.AsOf != "2026-10-30" {
		t.Errorf("title/date = %q %q", p.Title, p.AsOf)
	}
}

func TestParse_SingleSheetMismatchIsFlagged(t *testing.T) {
	p, err := Parse(buildXLSX(t, true, ppfasLike()), "HDFC Nifty 50 Index Fund")
	if err != nil {
		t.Fatal(err)
	}
	if p.Matched {
		t.Error("a single sheet whose title doesn't match should come back unmatched")
	}
}

func TestParse_RejectsNonWorkbooks(t *testing.T) {
	if _, err := Parse([]byte("\xd0\xcf\x11\xe0 legacy xls"), "x"); !errors.Is(err, ErrNotXLSX) {
		t.Errorf("err = %v, want ErrNotXLSX", err)
	}
	noTable := buildXLSX(t, true, fixtureSheet{name: "Sheet1", rows: [][]string{{"just", "notes"}}})
	if _, err := Parse(noTable, ""); err == nil {
		t.Error("a workbook without a portfolio table should be an error")
	}
}

func TestParseDate(t *testing.T) {
	cases := map[string]string{
		"Monthly Portfolio Statement as on October 31, 2026": "2026-10-31",
		"Portfolio as on 31-Oct-2026":                        "2026-10-31",
		"Portfolio as on 31-10-26":                           "2026-10-31",
		"MONTHLY PORTFOLIO STATEMENT AS ON 30 Oct 2026":      "2026-10-30",
		"Portfolio Statement as on October 31,2026":          "2026-10-31",
		"as on 31st October 2026":                            "2026-10-31",
		"as on 31 September 2026":                            "",
		"no date here":                                       "",
	}
	for in, want := range cases {
		if got := parseDate(in); got != want {
			t.Errorf("parseDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCodecRoundTrip(t *testing.T) {
	in := []models.Holding{
		{ISIN: "INE040A01034", Name: `HDFC "Bank"`, Sector: "Banks", Weight: 0.0749, Kind: KindEquity},
		{ISIN: "US02079K3059", Name: "Alphabet", Sector: "", Weight: 0.03, Kind: KindForeign},
		{ISIN: "INE154A01025", Name: "ITC", Sector: "FMCG", Weight: 0.01, Kind: KindHedged},
	}
	s, dropped, err := Encode(in)
	if err != nil || dropped != 0 {
		t.Fatalf("encode: %v, dropped %d", err, dropped)
	}
	out, err := Decode(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 || out[0] != in[0] || out[1] != in[1] || out[2] != in[2] {
		t.Errorf("round trip = %+v", out)
	}
	if _, err := Decode("not json"); err == nil {
		t.Error("garbage should fail to decode")
	}
}

func TestEncodeFitsOneCell(t *testing.T) {
	var many []models.Holding
	for i := 0; i < 2000; i++ {
		many = append(many, models.Holding{
			ISIN: fmt.Sprintf("INE%09d", i), Name: strings.Repeat("x", 40), Sector: "Sector",
			Weight: float64(2000-i) / 1e5, Kind: KindEquity,
		})
	}
	s, dropped, err := Encode(many)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) > maxCell || dropped == 0 {
		t.Errorf("len %d, dropped %d", len(s), dropped)
	}
	out, _ := Decode(s)
	if out[0].ISIN != "INE000000000" {
		t.Errorf("the largest positions should be kept, got %s first", out[0].ISIN)
	}
}
