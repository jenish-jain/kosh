// Command holdings imports mutual funds' monthly portfolio disclosures
// (the AMC Excel files) into the FundHoldings tab, for the fund-overlap view.
// It's driven by the /kosh-holdings Claude skill, but works by hand too.
//
// Run from backend/ so .env and credentials.json are found:
//
//	go run ./cmd/holdings status
//	go run ./cmd/holdings import --fund "Parag Parikh Flexi Cap Fund Direct Growth" \
//	    --file PPFCF.xlsx --amc PPFAS --dry-run
//
// Self-hosted spreadsheets only (SPREADSHEET_ID + service-account
// credentials). Without them, status reads dev_data.json and import can
// only --dry-run.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/joho/godotenv"

	"kosh/internal/holdings"
	"kosh/internal/models"
	"kosh/internal/store"
	sh "kosh/sheets"
)

func main() {
	_ = godotenv.Load()
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "status":
		err = status(os.Args[2:])
	case "import":
		err = importCmd(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage:
  holdings status [--json]
      List mutual funds with their value, SIP, category and the date of
      their imported portfolio (blank = never imported).
  holdings import --fund NAME --file PATH [--scheme NAME] [--amc NAME]
                  [--source URL] [--as-of YYYY-MM-DD] [--dry-run [--json]] [--force]
      Parse an AMC monthly-portfolio .xlsx and save it for fund NAME (the
      fund's name exactly as in the MF tab). --scheme picks the sheet in a
      multi-scheme workbook (defaults to --fund).
`)
}

// sheetRepos connects to the configured spreadsheet, or returns nil when
// none is configured (dev mode).
func sheetRepos() (*store.Repositories, *sh.Client, error) {
	id := os.Getenv("SPREADSHEET_ID")
	if id == "" {
		return nil, nil, nil
	}
	creds := sh.EnvOrDefault("CREDENTIALS_PATH", "credentials.json")
	if _, err := os.Stat(creds); err != nil {
		return nil, nil, fmt.Errorf("SPREADSHEET_ID is set but %s is missing", creds)
	}
	c, err := sh.NewClient(creds, id)
	if err != nil {
		return nil, nil, err
	}
	return store.NewRepositories(c), c, nil
}

type fundStatus struct {
	Fund     string  `json:"fund"`
	Category string  `json:"category"`
	Current  float64 `json:"current"`
	SIP      float64 `json:"sip"`
	AsOf     string  `json:"holdings_as_of"`
	AMC      string  `json:"amc"`
	Scheme   string  `json:"scheme"`
}

func status(args []string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	fs.Parse(args)

	var mf []models.MFRow
	var fh []models.FundHoldings
	repos, _, err := sheetRepos()
	if err != nil {
		return err
	}
	if repos != nil {
		if mf, err = repos.MF.All(); err != nil {
			return err
		}
		fh, _ = repos.FundHoldings.All() // tab may not exist yet
	} else {
		b, err := os.ReadFile("dev_data.json")
		if err != nil {
			return errors.New("no SPREADSHEET_ID and no dev_data.json — run from backend/")
		}
		var d models.Data
		if err := json.Unmarshal(b, &d); err != nil {
			return err
		}
		mf, fh = d.MF, d.FundHoldings
		fmt.Fprintln(os.Stderr, "(dev mode: reading dev_data.json)")
	}

	byFund := map[string]*fundStatus{}
	var order []string
	for _, m := range mf {
		k := strings.ToLower(strings.TrimSpace(m.Name))
		if k == "" {
			continue
		}
		s, ok := byFund[k]
		if !ok {
			s = &fundStatus{Fund: strings.TrimSpace(m.Name), Category: m.Category}
			byFund[k] = s
			order = append(order, k)
		}
		s.Current += m.Current
		s.SIP += m.SIP
	}
	for _, f := range fh {
		if s, ok := byFund[strings.ToLower(strings.TrimSpace(f.Fund))]; ok {
			s.AsOf, s.AMC, s.Scheme = f.AsOf, f.AMC, f.Scheme
		}
	}
	out := make([]fundStatus, 0, len(order))
	for _, k := range order {
		out = append(out, *byFund[k])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Current > out[j].Current })

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "FUND\tCATEGORY\tVALUE\tSIP/MO\tPORTFOLIO AS OF")
	for _, s := range out {
		asOf := s.AsOf
		if asOf == "" {
			asOf = "—"
		}
		fmt.Fprintf(tw, "%s\t%s\t%.0f\t%.0f\t%s\n", s.Fund, s.Category, s.Current, s.SIP, asOf)
	}
	return tw.Flush()
}

func importCmd(args []string) error {
	fs := flag.NewFlagSet("import", flag.ExitOnError)
	fund := fs.String("fund", "", "fund name exactly as in the MF tab (required)")
	file := fs.String("file", "", "path to the AMC monthly portfolio .xlsx (required)")
	scheme := fs.String("scheme", "", "scheme name to pick the sheet (default: --fund)")
	amc := fs.String("amc", "", "AMC name, for reference")
	source := fs.String("source", "", "where the file came from (URL)")
	asOf := fs.String("as-of", "", "portfolio date YYYY-MM-DD, if the file doesn't state one")
	dry := fs.Bool("dry-run", false, "parse and print, don't write")
	force := fs.Bool("force", false, "save even if the sheet title or fund name doesn't match")
	asJSON := fs.Bool("json", false, "with --dry-run: print the parsed portfolio as JSON instead of a summary")
	fs.Parse(args)
	if *fund == "" || *file == "" {
		return errors.New("--fund and --file are required")
	}
	if *scheme == "" {
		*scheme = *fund
	}

	data, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	p, err := holdings.Parse(data, *scheme)
	if err != nil {
		return err
	}
	if *asOf != "" {
		p.AsOf = *asOf
	}
	if *asJSON && *dry {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(models.FundHoldings{
			Fund: *fund, Scheme: p.Title, AMC: *amc, AsOf: p.AsOf, Source: *source, Holdings: p.Holdings,
		})
	}
	printSummary(p)
	if !p.Matched && !*force {
		return fmt.Errorf("the file's title %q doesn't contain every word of %q — check it's the right file, then rerun with --scheme or --force", p.Title, *scheme)
	}
	if p.AsOf == "" {
		return errors.New("couldn't find the portfolio date in the file — pass --as-of YYYY-MM-DD")
	}

	enc, dropped, err := holdings.Encode(p.Holdings)
	if err != nil {
		return err
	}
	if dropped > 0 {
		fmt.Printf("  note: %d smallest positions left out to fit one sheet cell\n", dropped)
	}
	if *dry {
		fmt.Println("  dry run — nothing saved")
		return nil
	}

	repos, client, err := sheetRepos()
	if err != nil {
		return err
	}
	if repos == nil {
		return errors.New("no SPREADSHEET_ID configured — only --dry-run is possible in dev mode")
	}

	mf, err := repos.MF.All()
	if err != nil {
		return err
	}
	if !hasFund(mf, *fund) && !*force {
		return fmt.Errorf("no fund named %q in the MF tab — use the name exactly as it appears there (see `holdings status`), or --force", *fund)
	}

	if err := client.EnsureTabs([]sh.TabDef{{Name: repos.FundHoldings.Sheet(), Columns: repos.FundHoldings.Columns()}}); err != nil {
		return fmt.Errorf("creating the FundHoldings tab: %w", err)
	}
	row := models.FundHoldings{
		Fund: *fund, Scheme: p.Title, AMC: *amc, AsOf: p.AsOf, Source: *source,
		HoldingsJSON: enc, Updated: time.Now().Format("2006-01-02"),
	}
	existing, err := repos.FundHoldings.All()
	if err != nil {
		return err
	}
	for _, e := range existing {
		if strings.EqualFold(strings.TrimSpace(e.Fund), strings.TrimSpace(*fund)) {
			err := repos.FundHoldings.Update(e.ID, map[string]any{
				"fund": row.Fund, "scheme": row.Scheme, "amc": row.AMC, "as_of": row.AsOf,
				"source": row.Source, "holdings": row.HoldingsJSON, "updated": row.Updated,
			})
			if err != nil {
				return err
			}
			fmt.Printf("✓ updated %s (portfolio as of %s)\n", *fund, p.AsOf)
			return nil
		}
	}
	row.ID = "fh-" + slug(*fund)
	if _, err := repos.FundHoldings.Add(row); err != nil {
		return err
	}
	fmt.Printf("✓ saved %s (portfolio as of %s)\n", *fund, p.AsOf)
	return nil
}

func hasFund(mf []models.MFRow, name string) bool {
	for _, m := range mf {
		if strings.EqualFold(strings.TrimSpace(m.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func printSummary(p *holdings.Portfolio) {
	fmt.Printf("%s  (sheet %q, as of %s)\n", p.Title, p.Sheet, orDash(p.AsOf))
	if !p.Matched {
		fmt.Println("  ⚠ sheet title doesn't contain every word of the scheme name")
	}
	kinds := []string{holdings.KindEquity, holdings.KindForeign, holdings.KindREIT, holdings.KindHedged, "other"}
	var parts []string
	for _, k := range kinds {
		if v := p.Totals[k]; v != 0 {
			parts = append(parts, fmt.Sprintf("%s %.1f%%", k, v*100))
		}
	}
	fmt.Printf("  %d holdings kept · %s\n", len(p.Holdings), strings.Join(parts, " · "))
	for i, h := range p.Holdings {
		if i == 5 {
			break
		}
		fmt.Printf("  %5.2f%%  %s  (%s, %s)\n", h.Weight*100, h.Name, orDash(h.Sector), h.Kind)
	}
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
