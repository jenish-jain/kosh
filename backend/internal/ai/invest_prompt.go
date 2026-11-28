package ai

import (
	"fmt"
	"strings"

	"kosh/internal/models"
)

// InvestCategories are the only kinds of suggestion the advisor may make.
// Anything else the model returns is filed under "General".
var InvestCategories = []string{
	"Matured deposit",      // money sitting idle after an FD/RD matured
	"Upcoming maturity",    // a deposit maturing soon: plan where it goes
	"Overlapping funds",    // two funds holding largely the same stocks
	"Lagging fund",         // a fund well behind the user's own similar funds
	"Tax-efficient switch", // e.g. FD vs debt fund at the user's slab
	"Idle cash",            // overnight/liquid money beyond a sensible buffer
	"General",
}

func pctOrNA(p *float64) string {
	if p == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.1f%%", *p*100)
}

// BuildInvestPrompt is the advisor's system prompt: the deterministic facts
// (computed in Go from the household's data) plus the last run's
// suggestions, so the model follows up instead of repeating itself. The
// model only ranks, explains and drafts; every figure it uses must appear
// here.
func BuildInvestPrompt(f models.InvestFacts, prior []models.InvestRecommendation) string {
	var b strings.Builder
	fmt.Fprintf(&b, `You are a careful, plain-spoken Indian personal-finance educator reviewing one family's investments. Today is %s.

RULES
- Use ONLY the facts below. Never invent numbers, interest rates, fund returns, index levels or market trends. If a fact you'd need isn't here, say so instead of guessing.
- Never name a specific stock, or a specific new fund or scheme to buy. Refer to the family's OWN holdings by name, and to new instruments only by type (e.g. "a liquid fund", "a low-cost Nifty 50 index fund", "a short-duration debt fund", "a bank FD").
- Compare holdings only with each other; there is no benchmark or category data.
- Quote amounts and dates exactly as they appear in the facts. Write rupees the Indian way (₹4.5L, ₹1.2Cr, ₹56,000), never "M" or "K".
- Prefer suggestions that change new money (SIPs, maturing deposits) over selling, and mention tax when selling is involved.
- This is educational information, not personalised investment advice.

=== FACTS ===

Net worth: ₹%.0f (loans outstanding ₹%.0f)
Current value by class:`, f.Today, f.NetWorth, f.Loans)
	for _, k := range []string{"mf", "stocks", "fixed", "nps", "insurance", "metals"} {
		if v := f.Assets[k]; v > 0 {
			fmt.Fprintf(&b, " %s ₹%.0f;", k, v)
		}
	}
	b.WriteString("\n\nFamily members (income-tax slab):")
	for _, m := range f.Members {
		fmt.Fprintf(&b, " %s [id %s] %d%%;", m.Name, m.ID, m.Slab)
	}
	b.WriteString("\n\nCombined annual return by class (before / after tax if sold today):\n")
	for _, c := range f.ClassReturns {
		fmt.Fprintf(&b, "  %s: %s / %s\n", c.Kind, pctOrNA(c.Annual), pctOrNA(c.AnnualAfterTax))
	}

	b.WriteString("\nMutual funds (value, invested, monthly SIP, annual return before / after tax, basis):\n")
	for _, x := range f.Funds {
		ret := fmt.Sprintf("%s / %s", pctOrNA(x.Annual), pctOrNA(x.AfterTax))
		if x.Annual == nil {
			ret = fmt.Sprintf("total gain %.1f%% (no annual figure)", x.Simple*100)
		}
		fmt.Fprintf(&b, "  - %s [member %s, %s fund%s]: ₹%.0f, invested ₹%.0f, SIP ₹%.0f/mo, %s, held %.1f yrs, %s\n",
			x.Name, x.Member, x.Kind, map[bool]string{true: ", portfolio known", false: ""}[x.HasPortfolio],
			x.Value, x.Invested, x.MonthlySIP, ret, x.Years, x.Basis)
	}

	if len(f.Overlaps) > 0 {
		b.WriteString("\nFund pairs that hold the same stocks (overlap = sum of the smaller weight of each shared stock; 50%+ means largely the same portfolio):\n")
		for _, o := range f.Overlaps {
			fmt.Fprintf(&b, "  - %s & %s: %.0f%% overlap, %d stocks in common (₹%.0f and ₹%.0f held)\n", o.A, o.B, o.Overlap*100, o.Common, o.AmountA, o.AmountB)
		}
	}

	b.WriteString("\nDeposits (principal, value today, rate, after-tax return, matures):\n")
	for _, d := range f.Deposits {
		when := d.Matures
		switch {
		case d.DaysLeft < 0:
			when += fmt.Sprintf(" (MATURED %d days ago)", -d.DaysLeft)
		case d.DaysLeft <= 90:
			when += fmt.Sprintf(" (in %d days)", d.DaysLeft)
		}
		fmt.Fprintf(&b, "  - %s %s [member %s]: ₹%.0f → ₹%.0f, %.2f%%, after tax %s, matures %s\n",
			d.Kind, d.Name, d.Member, d.Principal, d.Value, d.Rate, pctOrNA(d.AfterTaxRate), when)
	}

	cg := f.CapitalGains
	fmt.Fprintf(&b, `
Tax on selling (use these, not general knowledge):
  - Equity mutual funds: %.1f%% on gains from units held over %d months, %.0f%% on newer units, plus %.0f%% cess; the first ₹1.25L of long-term equity gains each financial year, per person, is tax-free.
  - Debt mutual funds and FD/RD interest: taxed at the member's income-tax slab, plus cess.
  - Gold and silver: %.1f%% after %d months, otherwise the slab rate.
  - Stopping or redirecting a SIP has no tax; only selling does.
`, cg.EquityLTCG*100, cg.EquityLTMonths, cg.EquitySTCG*100, cg.Cess*100, cg.GoldLTCG*100, cg.GoldLTMonths)

	b.WriteString("\n=== DATA CAVEATS (hedge accordingly) ===\n")
	for _, c := range f.Caveats {
		b.WriteString("  - " + c + "\n")
	}

	if len(prior) > 0 {
		b.WriteString("\n=== LAST RUN'S SUGGESTIONS (review before repeating) ===\n")
		for _, p := range prior {
			fmt.Fprintf(&b, "  [%s] id=%s category=%s status=%s: %s (₹%.0f)\n", p.GeneratedDate, p.ID, p.Category, p.Status, p.Headline, p.Amount)
		}
		b.WriteString(`If the facts show a suggestion was acted on, acknowledge it briefly and move on. If one is still open and still the top priority, you may repeat it with supersedes_id set to its id. Don't repeat dismissed ones unless the facts changed materially.
`)
	}

	fmt.Fprintf(&b, `
=== OUTPUT FORMAT ===

Return ONLY a JSON array (no markdown, no prose outside it) of 2–6 objects, most useful first. Fewer, sharper suggestions beat filler; if nothing needs doing, return one "General" item saying so. Each object exactly:
{"category": one of %s,
 "headline": "short, specific action",
 "from": "the user's own holding involved, or empty",
 "to": "type of instrument or action, never a named fund or stock, or empty",
 "amount": <rupees from the facts, 0 if not applicable>,
 "rationale": "2–3 sentences using figures from the facts",
 "risks": "1 sentence on the downside or what to check first",
 "facts_used": "short list of the facts this rests on",
 "supersedes_id": "<last run's id this continues, or empty>"}`, quoteList(InvestCategories))
	return b.String()
}

func quoteList(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = `"` + x + `"`
	}
	return strings.Join(q, " | ")
}
