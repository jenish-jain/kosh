package holdings

import (
	"encoding/json"
	"fmt"
	"sort"

	"kosh/internal/models"
)

// A fund's holdings are stored in one sheet cell as compact JSON:
//
//	[["INE040A01034","HDFC Bank Limited","Banks",0.0749,"e"], …]
//
// One row per fund keeps an import to a single write. A Sheets cell holds at
// most 50,000 characters; a typical equity fund encodes to 5–12K.
const maxCell = 45000

var kindCode = map[string]string{KindEquity: "e", KindForeign: "f", KindREIT: "r", KindHedged: "h"}
var codeKind = map[string]string{"e": KindEquity, "f": KindForeign, "r": KindREIT, "h": KindHedged}

// Encode packs holdings for the sheet. If they don't fit in one cell the
// smallest positions are dropped; dropped reports how many.
func Encode(hs []models.Holding) (s string, dropped int, err error) {
	sorted := append([]models.Holding(nil), hs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Weight > sorted[j].Weight })
	for n := len(sorted); n >= 0; n-- {
		rows := make([][]any, 0, n)
		for _, h := range sorted[:n] {
			rows = append(rows, []any{h.ISIN, h.Name, h.Sector, round6(h.Weight), kindCode[h.Kind]})
		}
		b, err := json.Marshal(rows)
		if err != nil {
			return "", 0, err
		}
		if len(b) <= maxCell {
			return string(b), len(sorted) - n, nil
		}
		// Trim in larger steps when far over the limit.
		if over := len(b) - maxCell; over > 2000 && n > 10 {
			n -= over / 100
		}
	}
	return "[]", len(sorted), nil
}

// Decode unpacks a cell written by Encode. Malformed entries are skipped.
func Decode(s string) ([]models.Holding, error) {
	if s == "" {
		return nil, nil
	}
	var rows [][]any
	if err := json.Unmarshal([]byte(s), &rows); err != nil {
		return nil, fmt.Errorf("decoding holdings: %w", err)
	}
	out := make([]models.Holding, 0, len(rows))
	for _, r := range rows {
		if len(r) < 5 {
			continue
		}
		isin, _ := r[0].(string)
		name, _ := r[1].(string)
		sector, _ := r[2].(string)
		w, _ := r[3].(float64)
		code, _ := r[4].(string)
		kind := codeKind[code]
		if isin == "" || kind == "" {
			continue
		}
		out = append(out, models.Holding{ISIN: isin, Name: name, Sector: sector, Weight: w, Kind: kind})
	}
	return out, nil
}
