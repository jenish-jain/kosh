package sheets

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type Client struct {
	svc           *sheets.Service
	spreadsheetID string
}

// TabDef describes a sheet tab and its required header columns in order.
type TabDef struct {
	Name    string
	Columns []string
}

func NewClient(credentialsPath, spreadsheetID string) (*Client, error) {
	ctx := context.Background()
	svc, err := sheets.NewService(ctx, option.WithCredentialsFile(credentialsPath))
	if err != nil {
		return nil, fmt.Errorf("creating sheets service: %w", err)
	}
	return &Client{svc: svc, spreadsheetID: spreadsheetID}, nil
}

// NewClientFromTokenSource returns a client acting as the OAuth user behind
// ts (hosted mode: the household owner's drive.file grant) rather than a
// service account.
func NewClientFromTokenSource(ctx context.Context, ts oauth2.TokenSource, spreadsheetID string) (*Client, error) {
	svc, err := sheets.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, fmt.Errorf("creating sheets service: %w", err)
	}
	return &Client{svc: svc, spreadsheetID: spreadsheetID}, nil
}

// CreateSpreadsheet creates a new, empty spreadsheet titled title in the
// Drive of the user behind ts and returns its ID. With the drive.file scope
// it's one of the few files Kosh can ever see in that Drive.
func CreateSpreadsheet(ctx context.Context, ts oauth2.TokenSource, title string) (string, error) {
	svc, err := sheets.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return "", fmt.Errorf("creating sheets service: %w", err)
	}
	ss, err := svc.Spreadsheets.Create(&sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{Title: title},
	}).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("creating spreadsheet: %w", err)
	}
	return ss.SpreadsheetId, nil
}

// EnsureTabs creates any missing tabs and writes the header row if row 1 is empty.
// Tabs are created in the order given. Existing tabs with existing row-1 content
// are left untouched. Returns the first fatal error; tab-level errors are logged.
func (c *Client) EnsureTabs(tabs []TabDef) error {
	meta, err := c.svc.Spreadsheets.Get(c.spreadsheetID).Do()
	if err != nil {
		return fmt.Errorf("reading spreadsheet metadata: %w", err)
	}

	existing := map[string]bool{}
	for _, s := range meta.Sheets {
		existing[s.Properties.Title] = true
	}

	for _, tab := range tabs {
		// Create tab if it doesn't exist.
		if !existing[tab.Name] {
			req := &sheets.BatchUpdateSpreadsheetRequest{
				Requests: []*sheets.Request{{
					AddSheet: &sheets.AddSheetRequest{
						Properties: &sheets.SheetProperties{Title: tab.Name},
					},
				}},
			}
			if _, err := c.svc.Spreadsheets.BatchUpdate(c.spreadsheetID, req).Do(); err != nil {
				fmt.Printf("  ✗ Could not create tab %q: %v\n", tab.Name, err)
				continue
			}
			fmt.Printf("  + Created tab %q\n", tab.Name)
		}

		// Write header row if row 1 is empty.
		resp, _ := c.svc.Spreadsheets.Values.Get(c.spreadsheetID, tab.Name+"!1:1").Do()
		if resp != nil && len(resp.Values) > 0 {
			c.extendHeader(tab, resp.Values[0])
			continue
		}
		header := make([]interface{}, len(tab.Columns))
		for i, col := range tab.Columns {
			header[i] = col
		}
		vr := &sheets.ValueRange{Values: [][]interface{}{header}}
		if _, err := c.svc.Spreadsheets.Values.
			Update(c.spreadsheetID, tab.Name+"!A1", vr).
			ValueInputOption("RAW").Do(); err != nil {
			fmt.Printf("  ✗ Could not write header for %q: %v\n", tab.Name, err)
			continue
		}
		fmt.Printf("  + Wrote header for %q\n", tab.Name)
	}
	return nil
}

// extendHeader adds column names a tab gained since it was created (e.g.
// History's per-class columns) to the right of its existing header. It
// only acts when the existing header is exactly the start of the expected
// one, so a header someone rearranged by hand is left alone.
func (c *Client) extendHeader(tab TabDef, have []interface{}) {
	missing := MissingHeaderColumns(have, tab.Columns)
	if len(missing) == 0 {
		fmt.Printf("  ✓ Tab %q — header present\n", tab.Name)
		return
	}
	cells := make([]interface{}, len(missing))
	for i, m := range missing {
		cells[i] = m
	}
	start := columnLetter(len(have))
	vr := &sheets.ValueRange{Values: [][]interface{}{cells}}
	if _, err := c.svc.Spreadsheets.Values.
		Update(c.spreadsheetID, tab.Name+"!"+start+"1", vr).
		ValueInputOption("RAW").Do(); err != nil {
		fmt.Printf("  ✗ Could not extend header for %q: %v\n", tab.Name, err)
		return
	}
	fmt.Printf("  + Added %d column(s) to %q\n", len(missing), tab.Name)
}

// MissingHeaderColumns returns the expected columns after the existing
// header, or nil if the existing header isn't a prefix of the expected one.
func MissingHeaderColumns(have []interface{}, want []string) []string {
	if len(have) >= len(want) {
		return nil
	}
	for i, h := range have {
		if strings.TrimSpace(fmt.Sprint(h)) != want[i] {
			return nil
		}
	}
	return want[len(have):]
}

// columnLetter turns a 0-based column index into its A1 letters (0 → A, 26 → AA).
func columnLetter(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// ReadSheet returns all rows (including header) from a named sheet.
func (c *Client) ReadSheet(name string) ([][]interface{}, error) {
	resp, err := c.svc.Spreadsheets.Values.Get(c.spreadsheetID, name).
		ValueRenderOption(valueRender).DateTimeRenderOption(dateRender).Do()
	if err != nil {
		return nil, fmt.Errorf("reading sheet %s: %w", name, err)
	}
	return NormalizeCells(resp.Values), nil
}

// Numbers are read unformatted: the formatted text depends on how wide a
// column is, and Sheets shows a large number in a narrow column as
// "1.52E+06", which loses precision. Dates keep their formatted text, which
// is what every date field expects ("2026-11-01", "Nov 26").
const (
	valueRender = "UNFORMATTED_VALUE"
	dateRender  = "FORMATTED_STRING"
)

// NormalizeCells turns unformatted cell values back into the plain strings
// the rest of Kosh reads: numbers in full without an exponent (a 12-digit
// PRAN stays "110012345678", not "1.10012345678e+11"), booleans as TRUE /
// FALSE like their displayed text.
func NormalizeCells(rows [][]interface{}) [][]interface{} {
	for _, r := range rows {
		for j, c := range r {
			switch v := c.(type) {
			case float64:
				r[j] = strconv.FormatFloat(v, 'f', -1, 64)
			case bool:
				if v {
					r[j] = "TRUE"
				} else {
					r[j] = "FALSE"
				}
			}
		}
	}
	return rows
}

// ReadSheets reads several tabs in one values.batchGet round trip.
// Implements store.BatchReader.
func (c *Client) ReadSheets(names []string) (map[string][][]interface{}, error) {
	resp, err := c.svc.Spreadsheets.Values.BatchGet(c.spreadsheetID).Ranges(names...).
		ValueRenderOption(valueRender).DateTimeRenderOption(dateRender).Do()
	if err != nil {
		return nil, fmt.Errorf("batch-reading sheets: %w", err)
	}
	if len(resp.ValueRanges) != len(names) {
		return nil, fmt.Errorf("batch-reading sheets: asked for %d ranges, got %d", len(names), len(resp.ValueRanges))
	}
	out := make(map[string][][]interface{}, len(names))
	for i, vr := range resp.ValueRanges {
		out[names[i]] = NormalizeCells(vr.Values) // responses come back in request order
	}
	return out, nil
}

// AppendRow adds a new row to the given sheet. Returns the new row number (1-indexed).
func (c *Client) AppendRow(sheetName string, row []interface{}) (int, error) {
	vr := &sheets.ValueRange{Values: [][]interface{}{row}}
	resp, err := c.svc.Spreadsheets.Values.
		Append(c.spreadsheetID, sheetName, vr).
		ValueInputOption("USER_ENTERED").
		InsertDataOption("INSERT_ROWS").
		Do()
	if err != nil {
		return 0, fmt.Errorf("appending to %s: %w", sheetName, err)
	}
	// Parse row number from updatedRange like "MF!A5:J5"
	parts := strings.Split(resp.Updates.UpdatedRange, "!")
	if len(parts) < 2 {
		return 0, nil
	}
	rowStr := strings.TrimFunc(parts[1], func(r rune) bool { return r < '0' || r > '9' })
	n, _ := strconv.Atoi(rowStr)
	return n, nil
}

// UpdateRow updates the row in sheetName where column A equals id.
func (c *Client) UpdateRow(sheetName, id string, row []interface{}) error {
	rows, err := c.ReadSheet(sheetName)
	if err != nil {
		return err
	}
	for i, r := range rows {
		if len(r) > 0 && fmt.Sprint(r[0]) == id {
			rowNum := i + 1
			rangeStr := fmt.Sprintf("%s!A%d", sheetName, rowNum)
			vr := &sheets.ValueRange{Values: [][]interface{}{row}}
			_, err := c.svc.Spreadsheets.Values.
				Update(c.spreadsheetID, rangeStr, vr).
				ValueInputOption("USER_ENTERED").
				Do()
			return err
		}
	}
	return fmt.Errorf("row with id %s not found in %s", id, sheetName)
}

// DeleteRow deletes the row in sheetName where column A equals id.
func (c *Client) DeleteRow(sheetName, id string) error {
	rows, err := c.ReadSheet(sheetName)
	if err != nil {
		return err
	}
	// Find the sheet ID
	meta, err := c.svc.Spreadsheets.Get(c.spreadsheetID).Do()
	if err != nil {
		return err
	}
	var sheetID int64
	for _, sh := range meta.Sheets {
		if sh.Properties.Title == sheetName {
			sheetID = sh.Properties.SheetId
			break
		}
	}
	for i, r := range rows {
		if len(r) > 0 && fmt.Sprint(r[0]) == id {
			rowIndex := int64(i)
			req := &sheets.BatchUpdateSpreadsheetRequest{
				Requests: []*sheets.Request{{
					DeleteDimension: &sheets.DeleteDimensionRequest{
						Range: &sheets.DimensionRange{
							SheetId:    sheetID,
							Dimension:  "ROWS",
							StartIndex: rowIndex,
							EndIndex:   rowIndex + 1,
						},
					},
				}},
			}
			_, err := c.svc.Spreadsheets.BatchUpdate(c.spreadsheetID, req).Do()
			return err
		}
	}
	return fmt.Errorf("row with id %s not found in %s", id, sheetName)
}

// ColStr returns cell[col] as string, empty if missing.
func ColStr(row []interface{}, col int) string {
	if col >= len(row) {
		return ""
	}
	return fmt.Sprint(row[col])
}

// ColFloat returns cell[col] as float64, 0 if missing or unparseable.
func ColFloat(row []interface{}, col int) float64 {
	s := ColStr(row, col)
	v, _ := strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
	return v
}

// ColInt returns cell[col] as int, 0 if missing.
func ColInt(row []interface{}, col int) int {
	return int(ColFloat(row, col))
}

// EnvOrDefault returns the env var or the default.
func EnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
