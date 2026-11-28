package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kosh/internal/models"
	"kosh/internal/tenant"
)

// InvestHandler serves POST /api/investments/recommendations/generate: the
// AI investment advisor. Built like TaxHandler — Go computes the facts,
// the model ranks and explains, and its output is checked before saving.
type InvestHandler struct {
	provider Provider
	tenants  tenant.Resolver
	loadData DataLoader
	isDemo   func(*http.Request) bool
	isSample func(*http.Request) bool
	now      func() time.Time
}

func NewInvestHandler(provider Provider, tenants tenant.Resolver, loadData DataLoader, isDemo, isSample func(*http.Request) bool) *InvestHandler {
	return &InvestHandler{provider: provider, tenants: tenants, loadData: loadData, isDemo: isDemo, isSample: isSample, now: time.Now}
}

const maxInvestItems = 6

func (h *InvestHandler) Generate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.isDemo != nil && h.isDemo(r) {
		writeJSONResp(w, map[string]any{
			"recommendations": []any{},
			"note":            "Investment suggestions aren't available in the demo. Self-host Kosh with AI_ENABLED=true and an AI provider configured to use them.",
		})
		return
	}

	t, ok := tenant.FromRequest(h.tenants, w, r)
	if !ok {
		return
	}
	data := h.loadData(r)
	now := h.now()
	facts := models.ComputeInvestFacts(data, now)
	prior := latestInvestCycle(data.InvestRecommendations)

	reply, err := h.provider.Chat(r.Context(), []Message{
		{Role: "system", Content: BuildInvestPrompt(facts, prior)},
		{Role: "user", Content: "Review our investments and give your suggestions now, in the output format specified."},
	})
	if err != nil {
		http.Error(w, `{"error":"`+jsonEscape(err.Error())+`"}`, http.StatusBadGateway)
		return
	}
	items, err := parseInvestItems(reply)
	if err != nil {
		http.Error(w, `{"error":"the AI's answer couldn't be read, please try again"}`, http.StatusBadGateway)
		return
	}

	priorIDs := map[string]bool{}
	for _, p := range prior {
		priorIDs[p.ID] = true
	}
	assets := 0.0
	for _, v := range facts.Assets {
		assets += v
	}
	today := now.Format("2006-01-02")
	stamp := strconv.FormatInt(now.UnixNano(), 36)
	out := make([]models.InvestRecommendation, 0, len(items))
	var supersedes []string
	for _, it := range items {
		rec, ok := it.toRecommendation(assets)
		if !ok {
			continue
		}
		rec.ID = fmt.Sprintf("ir%s-%d", stamp, len(out))
		rec.GeneratedDate = today
		rec.Status = "new"
		out = append(out, rec)
		if priorIDs[it.SupersedesID] {
			supersedes = append(supersedes, it.SupersedesID)
		} else {
			supersedes = append(supersedes, "")
		}
		if len(out) == maxInvestItems {
			break
		}
	}
	if len(out) == 0 {
		http.Error(w, `{"error":"the AI's answer had no usable suggestions, please try again"}`, http.StatusBadGateway)
		return
	}

	// Dev mode and demo sessions don't persist, like every other write there.
	if h.isSample == nil || !h.isSample(r) {
		repo := t.Repos.InvestRecommendations
		for i, id := range supersedes {
			if id != "" {
				_ = repo.Update(id, map[string]any{"superseded_by": out[i].ID})
			}
		}
		for _, rec := range out {
			if _, err := repo.Add(rec); err != nil {
				http.Error(w, `{"error":"saving suggestions: `+jsonEscape(err.Error())+`"}`, http.StatusInternalServerError)
				return
			}
		}
	}
	writeJSONResp(w, map[string]any{"recommendations": out})
}

type investItem struct {
	Category     string  `json:"category"`
	Headline     string  `json:"headline"`
	From         string  `json:"from"`
	To           string  `json:"to"`
	Amount       float64 `json:"amount"`
	Rationale    string  `json:"rationale"`
	Risks        string  `json:"risks"`
	FactsUsed    textish `json:"facts_used"`
	SupersedesID string  `json:"supersedes_id"`
}

// toRecommendation checks one item: it needs a headline and a rationale; an
// unknown category becomes "General"; an amount that's negative or larger
// than everything the family owns can't have come from the facts, so it's
// dropped to 0; text is trimmed to sane lengths before it reaches the sheet.
func (it investItem) toRecommendation(assets float64) (models.InvestRecommendation, bool) {
	headline, rationale := clip(it.Headline, 160), clip(it.Rationale, 900)
	if headline == "" || rationale == "" {
		return models.InvestRecommendation{}, false
	}
	cat := "General"
	for _, c := range InvestCategories {
		if strings.EqualFold(strings.TrimSpace(it.Category), c) {
			cat = c
		}
	}
	amount := it.Amount
	if amount < 0 || amount > assets {
		amount = 0
	}
	return models.InvestRecommendation{
		Category: cat, Headline: headline, From: clip(it.From, 160), To: clip(it.To, 160), Amount: amount,
		Rationale: rationale, Risks: clip(it.Risks, 400), FactsUsed: clip(string(it.FactsUsed), 400),
	}, true
}

// clip trims s and cuts it to n runes. A leading formula character is
// defused so the text can't run as a formula once it's in the sheet.
func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		s = strings.TrimSpace(string(r[:n])) + "…"
	}
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		s = "'" + s
	}
	return s
}

// textish accepts a string or a list of strings (models sometimes return
// facts_used as a list) and keeps it as one " · "-joined string.
type textish string

func (t *textish) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = textish(s)
		return nil
	}
	var xs []string
	if err := json.Unmarshal(b, &xs); err != nil {
		*t = ""
		return nil // an odd shape here isn't worth losing the suggestion over
	}
	*t = textish(strings.Join(xs, " · "))
	return nil
}

func parseInvestItems(text string) ([]investItem, error) {
	text = strings.TrimSpace(text)
	if i := strings.Index(text, "["); i >= 0 {
		text = text[i:]
	}
	if i := strings.LastIndex(text, "]"); i >= 0 {
		text = text[:i+1]
	}
	var items []investItem
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		return nil, err
	}
	return items, nil
}

// latestInvestCycle keeps only the newest run's rows, so the prompt's
// follow-up section doesn't grow forever.
func latestInvestCycle(rows []models.InvestRecommendation) []models.InvestRecommendation {
	latest := ""
	for _, r := range rows {
		if r.GeneratedDate > latest {
			latest = r.GeneratedDate
		}
	}
	var out []models.InvestRecommendation
	for _, r := range rows {
		if r.GeneratedDate == latest && latest != "" {
			out = append(out, r)
		}
	}
	return out
}

func writeJSONResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonEscape(s string) string {
	b, _ := json.Marshal(s)
	return strings.Trim(string(b), `"`)
}
