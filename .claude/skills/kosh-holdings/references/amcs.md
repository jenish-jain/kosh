# AMC portfolio recipes

How to get each AMC's **monthly** portfolio Excel. Verified against the
October 2026 files (published November 2026). Sites change, so if a recipe
fails, fall back to opening the page in the browser and reading the links.

Use a normal browser User-Agent with curl; several sites reject curl's
default:

```bash
UA="Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"
curl -sL -A "$UA" -o <file> "<url>"
```

| AMC | Fetch | File |
|---|---|---|
| PPFAS (Parag Parikh) | curl (link from page) | one per scheme |
| Quant | curl (predictable URL) | one per scheme |
| HDFC | curl (predictable URL) | one per scheme |
| Tata | curl (link from page) | one workbook, sheet per scheme |
| Nippon India | curl (predictable URL) | one workbook, sheet per scheme |
| PGIM India | browser (click to download) | one per scheme |
| Axis | browser (dropdowns) | one workbook, sheet per scheme |
| Motilal Oswal | curl (link from page, read in browser) | one workbook, sheet per scheme |

---

## PPFAS (Parag Parikh)

Page: `https://amc.ppfas.com/downloads/portfolio-disclosure/` (plain HTML).

```bash
curl -sL -A "$UA" https://amc.ppfas.com/downloads/portfolio-disclosure/ \
  | grep -oE 'href="/downloads/portfolio-disclosure/[0-9]{4}/[A-Z]+_PPFAS_Monthly_Portfolio_Report_[A-Za-z]+_[0-9]+_[0-9]{4}\.xlsx[^"]*"'
```

Links look like
`/downloads/portfolio-disclosure/2026/PPFCF_PPFAS_Monthly_Portfolio_Report_October_31_2026.xlsx?09112026`
(prefix with `https://amc.ppfas.com`). The scheme code comes first:
PPFCF Flexi Cap · PPTSF ELSS Tax Saver · PPLCF Large Cap · PPCHF
Conservative Hybrid · PPDAAF Dynamic Asset Allocation · PPAF Arbitrage ·
PPLF Liquid. A combined `PPFAS_Monthly_Portfolio_Report_….xls` also exists —
use the per-scheme `.xlsx`.

Flexi Cap shows `foreign` (US stocks), `reit` and a small `hedged` share —
that's expected.

## Quant

Files follow a fixed pattern:

```
https://quantmutual.com/Admin/disclouser/quant_<Scheme_Name>_<DD>_<Mon>_<YYYY>.xlsx
```

e.g. `quant_Small_Cap_Fund_30_Oct_2026.xlsx`, `quant_Multi_Cap_Fund_30_Oct_2026.xlsx`,
`quant_Large_and_Mid_Cap_Fund_…`, `quant_ELSS_Tax_Saver_Fund_…`,
`quant_Flexi_Cap_Fund_…`, `quant_Mid_Cap_Fund_…`. `<DD>` is the **last
business day** (Oct 2026 → 30, since the 31st was a Saturday). Note the
site's own misspelling `disclouser`.

If the guess 404s, open `https://quantmutual.com/statutory-disclosures` in
the browser → "MONTHLY PORTFOLIO - FUND - WISE" → year → month; the scheme
links appear as `<a>` tags with the real URLs.

Quant runs sizeable hedges; `hedged` 5–10% and `other` ~10% are normal.

## HDFC

The site blocks curl (403), but the files themselves download fine:

```
https://files.hdfcfund.com/s3fs-public/<YYYY-MM published>/Monthly%20<Scheme Name>%20-%20<DD>%20<Month>%20<YYYY>.xlsx
```

e.g. `…/s3fs-public/2026-11/Monthly%20HDFC%20Nifty%2050%20Index%20Fund%20-%2031%20October%202026.xlsx`.
The folder is the month it was **published** (the month after the
portfolio date). The scheme name is HDFC's own (`HDFC Nifty 50 Index Fund`,
`HDFC Flexi Cap Fund`, `HDFC Mid Cap Fund`, …). The `?VersionId=…` query on
the site's links isn't needed.

If the guess 404s: open
`https://www.hdfcfund.com/statutory-disclosure/portfolio/monthly-portfolio`
in the browser and read the hrefs of links whose text is
`Monthly <Scheme> - <date>.xlsx`.

## Tata

Page (plain HTML, curl works): `https://www.tatamutualfund.com/schemes-related/portfolio`

```bash
curl -sL -A "$UA" https://www.tatamutualfund.com/schemes-related/portfolio \
  | grep -oE 'https://www.tatamutualfund.com/system/files/[0-9-]+/Monthly[^"\\ ]*\.xlsx' | sort -u | tail
```

File names are irregular (`…as%20on%2031st%20October%202026....xlsx`,
sometimes with `%20%281%29`) — always take the link from the page. One
workbook covers every scheme (an `Index` sheet, then one sheet per scheme
code, e.g. TIPHF = India Pharma & Healthcare); pass the full scheme name as
`--scheme` and the parser picks the sheet. Weights are percentages; the
parser handles that.

## Nippon India

```
https://mf.nipponindiaim.com/InvestorServices/FactsheetsDocuments/NIMF-MONTHLY-PORTFOLIO-<DD>-<Mon>-<YY>.xls
```

e.g. `NIMF-MONTHLY-PORTFOLIO-31-Oct-26.xls`. The month is usually three
letters but not always (`31-July-26`), so if the guess fails, list them:

```bash
curl -sL -A "$UA" https://mf.nipponindiaim.com/investor-service/downloads/factsheet-portfolio-and-other-disclosures \
  | grep -oE '/InvestorServices/FactsheetsDocuments/NIMF-MONTHLY-PORTFOLIO-[^"'"'"' ]+' | sort -u
```

That list mixes years and isn't in date order — pick the month you want
(add `| grep -- '-26'` for 2026). Use the MONTHLY file, not
`NIMF-FORTNIGHTLY-PORTFOLIO-…`. Despite the
`.xls` name it's an .xlsx workbook. One sheet per scheme with two-letter
codes (EA = Large Cap); pass e.g. `--scheme "Nippon India Large Cap Fund"`.
The parser prefers the closest title, so it won't confuse Large Cap with
"Vision Large & Mid Cap".

## PGIM India

Needs the browser — files are served by clicking, with no plain links.

1. Open `https://www.pgimindia.com/mutual-funds/disclosures/Portfolios/Monthly-Portfolio`
   (the Equity tab is selected by default; LOAD MORE reveals older months).
2. Click the entry, e.g. `PGIM INDIA FLEXI CAP FUND Oct 2026`. Playwright
   saves the download under `.playwright-mcp/` (e.g.
   `PGIM-INDIA-FLEXI-CAP-FUND-Oct-2026.xlsx`).
3. Move it into your scratch directory before importing, and don't leave it
   in the repo.

## Axis

Needs the browser.

1. Open `https://www.axismf.com/statutory-disclosures`. A marketing overlay
   (`#wzrk_wrapper`) can block clicks — remove it via `browser_evaluate` if
   so.
2. Expand **8. Portfolios** → **1. Monthly Scheme Portfolios**.
3. Set the *Select a Year* and *Select a Month* comboboxes to the portfolio
   month (leave the scheme as Consolidated).
4. Click the download button next to **Monthly Portfolio DD-MM-YYYY** (not
   "Daily - Data", "Adhoc Portfolio" or the weekly entries). The file is
   `Final_Monthly_Portfolio_DD_MM_YYYY_<hash>.xlsx`, saved under
   `.playwright-mcp/` — move it to your scratch directory.

One workbook covers every scheme (sheet codes like AXISF25 = Focused Fund,
AXISONF = Overnight Fund).

## Motilal Oswal

Page: `https://www.motilaloswalmf.com/downloads/scheme-portfolio-details`
(JS-rendered — open it in the browser and read the `<a>` hrefs). The
monthly file is the entry titled **Scheme Portfolio Details <Month> <YYYY>**
(not the "Fortnightly Portfolio Report" ones). Its link is a plain file
that curl fetches fine, e.g.

```
https://www.motilaloswalmf.com/content/dam/motilal-mf/downloads/mf/month-end-portfolio/2026/nov/Scheme%20Portfolio%20Details%20October%202026.xlsx
```

The folder is the publication month (`2026/nov` for October), and older
names sometimes carry a `Copy%20of%20` prefix or abbreviated month, so take
the link from the page rather than guessing. One workbook covers every
scheme (sheet codes like YO07 = Midcap Fund); pass e.g.
`--scheme "Motilal Oswal Midcap Fund"`.

---

## An AMC that isn't listed

AMFI keeps a link to every AMC's disclosure page:

```bash
curl -sL -A "$UA" https://www.amfiindia.com/online-center/portfolio-disclosure \
  | grep -oE 'https?://[^"'"'"' \\]*' | grep -i '<amc domain>' | sort -u
```

Most AMCs publish .xlsx; the parser finds the table by its labels (ISIN,
instrument name, industry, % to NAV), so the layout rarely matters. Once a
new AMC works, add a recipe above.
