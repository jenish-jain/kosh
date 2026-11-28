// Package holdings reads mutual funds' monthly portfolio disclosures — the
// Excel files every AMC publishes under SEBI rules — into a list of the
// stocks each fund holds, for the fund-overlap view.
//
// AMCs don't share one layout: some publish one file per scheme, others one
// workbook with a sheet per scheme; the ISIN column may come first or
// fourth; weights may be fractions (0.0749) or percentages (7.49). Parse
// copes with all of these by locating things by their labels rather than
// fixed positions.
package holdings

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"kosh/internal/models"
)

// Portfolio is one scheme's parsed disclosure.
type Portfolio struct {
	Sheet    string // worksheet it was read from
	Title    string // scheme name line from the sheet's title rows
	AsOf     string // portfolio date, YYYY-MM-DD ("" if not found)
	Holdings []models.Holding
	// Totals is the weight (fraction of net assets) per section, including
	// "other" for debt, cash and everything else that isn't kept.
	Totals map[string]float64
	// Matched is false when the workbook had a single portfolio sheet whose
	// title doesn't contain every word of the requested scheme name, so the
	// caller should double-check it picked the right file.
	Matched bool
}

// Kinds kept in Portfolio.Holdings.
const (
	KindEquity  = "equity"
	KindForeign = "foreign"
	KindREIT    = "reit"
	KindHedged  = "hedged"
	kindOther   = "other"
)

// Parse reads an .xlsx disclosure and returns the portfolio for scheme. An
// empty scheme is allowed only when the workbook holds a single portfolio.
func Parse(data []byte, scheme string) (*Portfolio, error) {
	sheets, err := readWorkbook(data)
	if err != nil {
		return nil, err
	}

	type candidate struct {
		s      sheet
		h      header
		title  string
		score  float64
		hasAll bool
	}
	var cands []candidate
	want := tokens(scheme)
	for _, s := range sheets {
		h, ok := findHeader(s.Rows)
		if !ok {
			continue
		}
		c := candidate{s: s, h: h}
		c.title, c.score, c.hasAll = matchTitle(s, h.row, want)
		cands = append(cands, c)
	}
	if len(cands) == 0 {
		return nil, errors.New("no portfolio table found (looked for a header row with an ISIN column)")
	}

	var pick *candidate
	switch {
	case len(cands) == 1:
		pick = &cands[0]
	case len(want) == 0:
		return nil, fmt.Errorf("workbook has %d portfolios; pass the scheme name to choose one", len(cands))
	default:
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].hasAll != cands[j].hasAll {
				return cands[i].hasAll
			}
			return cands[i].score > cands[j].score
		})
		if !cands[0].hasAll {
			return nil, fmt.Errorf("no sheet matches scheme %q (closest: %q)", scheme, cands[0].title)
		}
		if len(cands) > 1 && cands[1].hasAll && cands[1].score == cands[0].score {
			return nil, fmt.Errorf("scheme %q is ambiguous: %q and %q both match", scheme, cands[0].title, cands[1].title)
		}
		pick = &cands[0]
	}

	p, err := readPortfolio(pick.s, pick.h)
	if err != nil {
		return nil, err
	}
	p.Sheet = pick.s.Name
	p.Title = pick.title
	p.Matched = len(want) == 0 || pick.hasAll
	p.AsOf = findAsOf(pick.s.Rows[:pick.h.row])
	return p, nil
}

// header locates the portfolio table: its row and the columns that matter.
type header struct {
	row                        int
	isin, name, sector, weight int
}

func findHeader(rows [][]string) (header, bool) {
	for i, r := range rows {
		h := header{row: i, isin: -1, name: -1, sector: -1, weight: -1}
		rating := -1
		for j, c := range r {
			l := strings.ToLower(c)
			switch {
			case strings.Contains(l, "isin"):
				if h.isin < 0 {
					h.isin = j
				}
			case strings.Contains(l, "instrument"), strings.Contains(l, "name of"),
				l == "name", l == "security", l == "company", strings.Contains(l, "issuer"):
				if h.name < 0 {
					h.name = j
				}
			case strings.Contains(l, "industry"), strings.Contains(l, "sector"):
				if h.sector < 0 {
					h.sector = j
				}
			case strings.Contains(l, "rating"):
				if rating < 0 {
					rating = j
				}
			case isWeightHeader(l):
				if h.weight < 0 {
					h.weight = j
				}
			}
		}
		if h.sector < 0 {
			h.sector = rating
		}
		if h.isin >= 0 && h.name >= 0 && h.weight >= 0 {
			return h, true
		}
	}
	return header{}, false
}

func isWeightHeader(l string) bool {
	if strings.Contains(l, "yield") || strings.Contains(l, "ytm") {
		return false
	}
	return (strings.Contains(l, "%") && (strings.Contains(l, "nav") || strings.Contains(l, "net asset") || strings.Contains(l, "aum"))) ||
		strings.Contains(l, "% to") || strings.Contains(l, "% of")
}

var isinRe = regexp.MustCompile(`^[A-Z]{2}[A-Z0-9]{9}[0-9]$`)

func readPortfolio(s sheet, h header) (*Portfolio, error) {
	type key struct{ isin, kind string }
	agg := map[key]*models.Holding{}
	var order []key
	totals := map[string]float64{}
	section := ""

	cell := func(r []string, j int) string {
		if j < 0 || j >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[j])
	}

	for _, r := range s.Rows[h.row+1:] {
		isin := strings.ToUpper(cell(r, h.isin))
		if !isinRe.MatchString(isin) {
			if k := classify(headingText(r)); k != "" {
				section = k
			}
			continue
		}
		name := cell(r, h.name)
		w, err := parseWeight(cell(r, h.weight))
		if name == "" || err != nil {
			continue
		}
		kind := section
		if kind == "" {
			kind = guessKind(isin)
		}
		totals[kind] += w
		if kind == kindOther {
			continue
		}
		k := key{isin, kind}
		if hh, ok := agg[k]; ok {
			hh.Weight += w
			continue
		}
		agg[k] = &models.Holding{ISIN: isin, Name: cleanName(name), Sector: cell(r, h.sector), Weight: w, Kind: kind}
		order = append(order, k)
	}

	var sum float64
	for _, v := range totals {
		sum += v
	}
	if sum == 0 {
		return nil, errors.New("portfolio table has no holdings with a weight")
	}
	// Percent vs fraction: a whole portfolio sums to ~1 as fractions or ~100
	// as percentages. Anything well above 1 means percentages.
	scale := 1.0
	if sum > 1.5 {
		scale = 0.01
	}

	p := &Portfolio{Totals: map[string]float64{}}
	for k, v := range totals {
		p.Totals[k] = round6(v * scale)
	}
	for _, k := range order {
		hh := *agg[k]
		hh.Weight = round6(hh.Weight * scale)
		p.Holdings = append(p.Holdings, hh)
	}
	sort.SliceStable(p.Holdings, func(i, j int) bool { return p.Holdings[i].Weight > p.Holdings[j].Weight })
	return p, nil
}

// headingText is a row's text cells joined, numbers dropped — the label of a
// section heading like "Equity & Equity related" or "Sub Total".
func headingText(r []string) string {
	var parts []string
	for _, c := range r {
		c = strings.TrimSpace(c)
		if c == "" || c == "|" {
			continue
		}
		if _, err := strconv.ParseFloat(strings.ReplaceAll(c, ",", ""), 64); err == nil {
			continue
		}
		parts = append(parts, c)
	}
	return strings.ToLower(strings.Join(parts, " "))
}

// classify maps a section heading to a holding kind, or "" when the row
// isn't a section change (sub-headings like "(a) Listed", totals, notes).
func classify(h string) string {
	if h == "" || strings.Contains(h, "total") {
		return ""
	}
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(h, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("arbitrage", "derivative", "futures", "hedg"):
		return KindHedged
	case has("foreign", "overseas", "international", "adr", "gdr"):
		return KindForeign
	case has("reit", "invit", "real estate investment", "infrastructure investment trust"):
		return KindREIT
	case has("equity"):
		return KindEquity
	case has("debt", "money market", "treasury", "t-bill", "tbill", "certificate of deposit",
		"commercial paper", "bond", "debenture", "government", "sovereign", "treps", "repo",
		"cblo", "cash", "net current", "receivable", "mutual fund", "fund units", "units of",
		"others", "gold", "silver", "margin", "fixed deposit", "deposits", "securitised"):
		return kindOther
	}
	return ""
}

// guessKind covers holdings listed before any recognisable heading.
func guessKind(isin string) string {
	switch {
	case strings.HasPrefix(isin, "INE"):
		return KindEquity
	case strings.HasPrefix(isin, "IN"):
		return kindOther // INF = fund units, IN0/IN1… = government securities
	default:
		return KindForeign
	}
}

func parseWeight(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.ReplaceAll(s, ",", ""), "%"))
	if s == "" || s == "-" {
		return 0, errors.New("empty")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return v, nil
}

// cleanName drops footnote markers some AMCs append ("HDFC Bank Ltd.£").
func cleanName(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "£$#*^~@ ")
}

func round6(v float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 6, 64), 64)
	return r
}

// --- scheme matching ---

var (
	nonWord   = regexp.MustCompile(`[^a-z0-9]+`)
	parenText = regexp.MustCompile(`\([^)]*\)?`)
	stopWords = map[string]bool{
		"fund": true, "direct": true, "regular": true, "plan": true, "growth": true,
		"option": true, "idcw": true, "dividend": true, "the": true, "an": true, "a": true,
		"of": true, "scheme": true, "mutual": true, "mf": true, "formerly": true, "known": true, "as": true,
	}
)

// tokens normalises a scheme name to its distinguishing words:
// "Tata India Pharma & Healthcare Fund Direct Growth" → tata india pharma and healthcare.
func tokens(s string) []string {
	s = strings.ToLower(parenText.ReplaceAllString(s, " "))
	s = strings.ReplaceAll(s, "&", " and ")
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.Fields(nonWord.ReplaceAllString(s, " ")) {
		if stopWords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// matchTitle scores how well a sheet's title rows name the wanted scheme.
// Each title line (and the sheet name) is compared on its own; a line
// matches when it contains every wanted word, and the closest such line
// (Jaccard similarity) sets the score — so "Nippon India Large Cap" prefers
// the Large Cap sheet over "Nippon India Vision Large & Mid Cap".
func matchTitle(s sheet, headerRow int, want []string) (title string, score float64, hasAll bool) {
	var lines []string
	for _, r := range s.Rows[:headerRow] {
		for _, c := range r {
			if c = strings.TrimSpace(c); c != "" && !strings.EqualFold(c, "index") {
				lines = append(lines, c)
			}
		}
	}
	// The sheet name goes last: it's often a code ("AXISF25") and only a
	// fallback for the title, but sometimes the clearest label ("Flexi Cap").
	lines = append(lines, s.Name)
	for _, l := range lines {
		got := tokens(l)
		if len(got) == 0 {
			continue
		}
		if title == "" && len(got) >= 2 && !looksLikeDateLine(l) {
			title = firstLine(l)
		}
		if len(want) == 0 {
			continue
		}
		set := map[string]bool{}
		for _, g := range got {
			set[g] = true
		}
		common := 0
		for _, w := range want {
			if set[w] {
				common++
			}
		}
		all := common == len(want)
		j := float64(common) / float64(len(want)+len(got)-common)
		if all && (!hasAll || j > score) {
			hasAll, score, title = true, j, firstLine(l)
		} else if !hasAll && j > score {
			score, title = j, firstLine(l)
		}
	}
	return title, score, hasAll
}

func firstLine(s string) string {
	s = strings.TrimSpace(parenText.ReplaceAllString(s, ""))
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func looksLikeDateLine(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, "as on") || strings.Contains(l, "as at") || strings.Contains(l, "portfolio")
}

// --- as-of date ---

var (
	dmyName = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th)?[\s\-/.]+([a-z]{3,9})[\s\-/.,]+(\d{4}|\d{2})\b`)
	mdyName = regexp.MustCompile(`(?i)\b([a-z]{3,9})\s+(\d{1,2})(?:st|nd|rd|th)?\s*,?\s*(\d{4})\b`)
	dmyNum  = regexp.MustCompile(`\b(\d{1,2})[-/.](\d{1,2})[-/.](\d{4}|\d{2})\b`)
)

// findAsOf looks through the title rows for the portfolio date, preferring
// lines that say "as on" / "as at" / "portfolio".
func findAsOf(rows [][]string) string {
	var preferred, rest []string
	for _, r := range rows {
		for _, c := range r {
			if c == "" {
				continue
			}
			if looksLikeDateLine(c) {
				preferred = append(preferred, c)
			} else {
				rest = append(rest, c)
			}
		}
	}
	for _, l := range append(preferred, rest...) {
		if d := parseDate(l); d != "" {
			return d
		}
	}
	return ""
}

func parseDate(s string) string {
	if m := dmyName.FindStringSubmatch(s); m != nil {
		if d := mkDate(m[3], monthNum(m[2]), m[1]); d != "" {
			return d
		}
	}
	if m := mdyName.FindStringSubmatch(s); m != nil {
		if d := mkDate(m[3], monthNum(m[1]), m[2]); d != "" {
			return d
		}
	}
	if m := dmyNum.FindStringSubmatch(s); m != nil {
		mo, _ := strconv.Atoi(m[2])
		if d := mkDate(m[3], mo, m[1]); d != "" {
			return d
		}
	}
	return ""
}

func monthNum(s string) int {
	if len(s) < 3 {
		return 0
	}
	switch strings.ToLower(s[:3]) {
	case "jan":
		return 1
	case "feb":
		return 2
	case "mar":
		return 3
	case "apr":
		return 4
	case "may":
		return 5
	case "jun":
		return 6
	case "jul":
		return 7
	case "aug":
		return 8
	case "sep":
		return 9
	case "oct":
		return 10
	case "nov":
		return 11
	case "dec":
		return 12
	}
	return 0
}

func mkDate(year string, month int, day string) string {
	y, err1 := strconv.Atoi(year)
	d, err2 := strconv.Atoi(day)
	if err1 != nil || err2 != nil || month < 1 || month > 12 || d < 1 || d > 31 {
		return ""
	}
	if y < 100 {
		y += 2000
	}
	if y < 2000 || y > 2100 {
		return ""
	}
	t := time.Date(y, time.Month(month), d, 0, 0, 0, 0, time.UTC)
	if t.Day() != d { // e.g. 31 Sep
		return ""
	}
	return t.Format("2006-01-02")
}
