package holdings

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// A minimal .xlsx reader: just enough of the Office Open XML spreadsheet
// format to read cell text from AMC portfolio disclosures. It reads shared
// strings, inline strings and plain values. Styles, formulas and dates are
// ignored, since the cells the parser needs are text and plain numbers.

// sheet is one worksheet as a grid of cell text, rows top to bottom.
type sheet struct {
	Name string
	Rows [][]string
}

// ErrNotXLSX is returned for legacy binary .xls files and anything else
// that isn't a zip-based workbook.
var ErrNotXLSX = errors.New("not an .xlsx workbook (legacy .xls files must be re-saved as .xlsx)")

// maxPart caps how much of any one zip entry is read, so a malformed or
// hostile file can't exhaust memory. Real disclosure sheets are a few MB.
const maxPart = 64 << 20

// maxRows bounds a sheet's row count; disclosures run to a few hundred rows.
const maxRows = 20000

func readWorkbook(data []byte) ([]sheet, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, ErrNotXLSX
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	if files["xl/workbook.xml"] == nil {
		return nil, ErrNotXLSX
	}

	shared, err := readSharedStrings(files["xl/sharedStrings.xml"])
	if err != nil {
		return nil, err
	}
	targets, err := readRels(files["xl/_rels/workbook.xml.rels"])
	if err != nil {
		return nil, err
	}

	var wb struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := decodePart(files["xl/workbook.xml"], &wb); err != nil {
		return nil, fmt.Errorf("reading workbook: %w", err)
	}

	var out []sheet
	for _, s := range wb.Sheets {
		target := targets[s.RID]
		if target == "" {
			continue
		}
		// Targets are relative to xl/ unless absolute ("/xl/worksheets/…").
		if strings.HasPrefix(target, "/") {
			target = strings.TrimPrefix(target, "/")
		} else {
			target = path.Join("xl", target)
		}
		f := files[target]
		if f == nil {
			continue
		}
		rows, err := readSheetRows(f, shared)
		if err != nil {
			return nil, fmt.Errorf("reading sheet %q: %w", s.Name, err)
		}
		out = append(out, sheet{Name: s.Name, Rows: rows})
	}
	if len(out) == 0 {
		return nil, errors.New("workbook has no readable sheets")
	}
	return out, nil
}

func openPart(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, maxPart+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxPart {
		return nil, fmt.Errorf("%s is too large", f.Name)
	}
	return b, nil
}

func decodePart(f *zip.File, v any) error {
	b, err := openPart(f)
	if err != nil {
		return err
	}
	return xml.Unmarshal(b, v)
}

func readRels(f *zip.File) (map[string]string, error) {
	out := map[string]string{}
	if f == nil {
		return out, nil
	}
	var rels struct {
		Rel []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := decodePart(f, &rels); err != nil {
		return nil, fmt.Errorf("reading workbook relationships: %w", err)
	}
	for _, r := range rels.Rel {
		out[r.ID] = r.Target
	}
	return out, nil
}

// richText is a string item: plain <t>, or rich text runs <r><t>…</t></r>.
type richText struct {
	T string `xml:"t"`
	R []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (s richText) text() string {
	if len(s.R) == 0 {
		return s.T
	}
	var b strings.Builder
	b.WriteString(s.T)
	for _, r := range s.R {
		b.WriteString(r.T)
	}
	return b.String()
}

func readSharedStrings(f *zip.File) ([]string, error) {
	if f == nil {
		return nil, nil
	}
	var sst struct {
		SI []richText `xml:"si"`
	}
	if err := decodePart(f, &sst); err != nil {
		return nil, fmt.Errorf("reading shared strings: %w", err)
	}
	out := make([]string, len(sst.SI))
	for i, si := range sst.SI {
		out[i] = si.text()
	}
	return out, nil
}

func readSheetRows(f *zip.File, shared []string) ([][]string, error) {
	var ws struct {
		Rows []struct {
			R     int `xml:"r,attr"`
			Cells []struct {
				Ref    string    `xml:"r,attr"`
				Type   string    `xml:"t,attr"`
				Value  string    `xml:"v"`
				Inline *richText `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := decodePart(f, &ws); err != nil {
		return nil, err
	}

	var rows [][]string
	for i, r := range ws.Rows {
		rowNum := r.R
		if rowNum <= 0 {
			rowNum = i + 1
		}
		if rowNum > maxRows {
			break
		}
		var cells []string
		for j, c := range r.Cells {
			col := j
			if c.Ref != "" {
				col = colIndex(c.Ref)
			}
			if col < 0 || col > 200 {
				continue
			}
			var v string
			switch c.Type {
			case "s":
				if n, err := strconv.Atoi(c.Value); err == nil && n >= 0 && n < len(shared) {
					v = shared[n]
				}
			case "inlineStr":
				if c.Inline != nil {
					v = c.Inline.text()
				}
			default:
				v = c.Value
			}
			for len(cells) <= col {
				cells = append(cells, "")
			}
			cells[col] = strings.TrimSpace(v)
		}
		// Keep row positions stable (blank rows stay blank) so callers can
		// reason about "the rows just above the header".
		for len(rows) < rowNum-1 {
			rows = append(rows, nil)
		}
		if rowNum-1 < len(rows) {
			rows[rowNum-1] = cells
		} else {
			rows = append(rows, cells)
		}
	}
	return rows, nil
}

// colIndex turns a cell reference like "AB12" into a 0-based column (27).
func colIndex(ref string) int {
	n := 0
	for _, ch := range ref {
		if ch >= 'A' && ch <= 'Z' {
			n = n*26 + int(ch-'A'+1)
		} else if ch >= 'a' && ch <= 'z' {
			n = n*26 + int(ch-'a'+1)
		} else {
			break
		}
	}
	return n - 1
}
