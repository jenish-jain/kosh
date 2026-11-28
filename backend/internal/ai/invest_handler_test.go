package ai_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kosh/internal/ai"
	"kosh/internal/models"
	"kosh/internal/store"
	"kosh/internal/tenant"
)

func investData(prior ...models.InvestRecommendation) *models.Data {
	d := &models.Data{
		Members: []models.Member{{ID: "you", Name: "Asha", Slab: 30}},
		MF: []models.MFRow{
			{ID: "m1", Name: "Alpha Index Fund", Member: "you", Invested: 100000, Current: 130000, SIP: 5000},
			{ID: "m2", Name: "Beta Large Cap Fund", Member: "you", Invested: 50000, Current: 60000},
		},
		Fixed: []models.Fixed{
			{ID: "f1", Kind: "FD", Name: "Crestmark Bank", Member: "you", Principal: 50000, CurrentValue: 56000, Rate: 7, Opened: "2024-11-01", Matures: "2026-11-01"},
		},
		FundHoldings: []models.FundHoldings{
			{Fund: "Alpha Index Fund", Holdings: []models.Holding{{ISIN: "X", Weight: 0.4, Kind: "equity"}, {ISIN: "Y", Weight: 0.3, Kind: "equity"}}},
			{Fund: "Beta Large Cap Fund", Holdings: []models.Holding{{ISIN: "X", Weight: 0.35, Kind: "equity"}, {ISIN: "Y", Weight: 0.25, Kind: "equity"}}},
		},
		InvestRecommendations: prior,
	}
	d.Returns, d.ClassReturns = models.ComputeReturns(d, time.Now())
	return d
}

func newInvestHandler(t *testing.T, p ai.Provider, d *models.Data, isDemo, isSample bool) (*ai.InvestHandler, *store.FakeSheetsAPI) {
	t.Helper()
	fake := store.NewFakeSheetsAPI()
	repos := store.NewRepositories(fake)
	cols := repos.InvestRecommendations.Columns()
	header := make([]interface{}, len(cols))
	for i, c := range cols {
		header[i] = c
	}
	fake.Data["InvestRecommendations"] = [][]interface{}{header}
	for _, r := range d.InvestRecommendations {
		fake.Data["InvestRecommendations"] = append(fake.Data["InvestRecommendations"], []interface{}{r.ID, r.GeneratedDate, r.Category, r.Headline, "", "", "0", "", "", "", r.Status, ""})
	}
	h := ai.NewInvestHandler(p, tenant.Single(&tenant.Tenant{ID: "default", API: fake, Repos: repos}),
		func(*http.Request) *models.Data { return d },
		func(*http.Request) bool { return isDemo },
		func(*http.Request) bool { return isSample })
	return h, fake
}

func investGenerate(h *ai.InvestHandler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.Generate(rec, httptest.NewRequest(http.MethodPost, "/api/investments/recommendations/generate", nil))
	return rec
}

func TestInvestHandler_PromptCarriesTheFacts(t *testing.T) {
	p := &stubProvider{reply: `[{"category":"General","headline":"All fine","rationale":"Nothing to do."}]`}
	h, _ := newInvestHandler(t, p, investData(), false, true)
	if rec := investGenerate(h); rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	sys := p.lastMsg[0].Content
	for _, want := range []string{
		"Alpha Index Fund", "MATURED", "Crestmark Bank",
		"Alpha Index Fund & Beta Large Cap Fund: 60% overlap", // 0.35 + 0.25
		"Never name a specific stock", "Asha [id you] 30%",
		"Equity mutual funds: 12.5% on gains from units held over 12 months", "₹1.25L",
	} {
		if !strings.Contains(sys, want) {
			t.Errorf("prompt is missing %q", want)
		}
	}
}

func TestInvestHandler_ChecksTheModelsOutput(t *testing.T) {
	p := &stubProvider{reply: "Here you go:\n" + `[
		{"category":"Matured deposit","headline":"Reinvest the Crestmark FD","from":"Crestmark Bank FD","to":"a liquid fund","amount":56000,"rationale":"It matured and is idle.","risks":"Check the bank's renewal rate first.","facts_used":["FD matured","30% slab"]},
		{"category":"Crypto tips","headline":"=HYPERLINK(\"x\")","amount":-5,"rationale":"Made-up category.","supersedes_id":"nope"},
		{"category":"Overlapping funds","headline":"Merge overlapping funds","amount":99999999999,"rationale":"They overlap 60%."},
		{"category":"General","headline":"","rationale":"No headline, dropped."}
	]`}
	h, fake := newInvestHandler(t, p, investData(), false, false)
	rec := investGenerate(h)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var body struct{ Recommendations []models.InvestRecommendation }
	json.Unmarshal(rec.Body.Bytes(), &body)
	got := body.Recommendations
	if len(got) != 3 {
		t.Fatalf("want 3 usable items, got %d: %+v", len(got), got)
	}
	if got[0].Category != "Matured deposit" || got[0].Amount != 56000 || got[0].Status != "new" || got[0].FactsUsed != "FD matured · 30% slab" {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].Category != "General" || got[1].Amount != 0 || !strings.HasPrefix(got[1].Headline, "'=") {
		t.Errorf("unknown category, negative amount and formula should be neutralised: %+v", got[1])
	}
	if got[2].Amount != 0 {
		t.Errorf("an amount above everything owned can't be from the facts: %v", got[2].Amount)
	}
	if rows := fake.Data["InvestRecommendations"]; len(rows) != 4 {
		t.Errorf("want 3 rows saved, sheet has %d rows incl. header", len(rows))
	}
}

func TestInvestHandler_FollowsUpOnTheLastRun(t *testing.T) {
	prior := []models.InvestRecommendation{
		{ID: "old1", GeneratedDate: "2026-10-01", Category: "Matured deposit", Headline: "Reinvest the FD", Status: "dismissed"},
		{ID: "older", GeneratedDate: "2026-09-01", Category: "General", Headline: "Ancient", Status: "new"},
	}
	p := &stubProvider{reply: `[{"category":"Matured deposit","headline":"Still: reinvest the FD","rationale":"Still idle.","supersedes_id":"old1"}]`}
	h, fake := newInvestHandler(t, p, investData(prior...), false, false)
	if rec := investGenerate(h); rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	sys := p.lastMsg[0].Content
	if !strings.Contains(sys, "id=old1") || strings.Contains(sys, "Ancient") {
		t.Error("the prompt should show only the latest run")
	}
	var supersededBy string
	for _, row := range fake.Data["InvestRecommendations"][1:] {
		if row[0] == "old1" && len(row) > 11 {
			supersededBy, _ = row[11].(string)
		}
	}
	if !strings.HasPrefix(supersededBy, "ir") {
		t.Errorf("old1 should point at its replacement, got %q", supersededBy)
	}
}

func TestInvestHandler_DemoAndBadReplies(t *testing.T) {
	p := &stubProvider{reply: `[]`}
	h, _ := newInvestHandler(t, p, investData(), true, true)
	if rec := investGenerate(h); rec.Code != http.StatusOK || p.calls != 0 || !strings.Contains(rec.Body.String(), "demo") {
		t.Errorf("demo should answer with a note and not call the provider: %d %s", rec.Code, rec.Body)
	}
	for _, reply := range []string{"not json", `[{"headline":"","rationale":""}]`} {
		h, _ := newInvestHandler(t, &stubProvider{reply: reply}, investData(), false, true)
		if rec := investGenerate(h); rec.Code != http.StatusBadGateway {
			t.Errorf("reply %q: status %d, want 502", reply, rec.Code)
		}
	}
}
