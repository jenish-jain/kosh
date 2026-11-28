package api_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kosh/internal/api"
	"kosh/internal/models"
	"kosh/internal/store"
	"kosh/internal/tenant"
)

// liveTenant returns a tenant whose fake spreadsheet has every data tab's
// header row (as EnsureTabs would create) plus one Members row.
func liveTenant(t *testing.T, id, memberName string) (*tenant.Tenant, *store.FakeSheetsAPI) {
	t.Helper()
	fake := store.NewFakeSheetsAPI()
	tn := tenant.New(id, fake)
	for _, r := range append(registryRepos(tn), tn.Repos.FundHoldings) {
		header := make([]interface{}, len(r.Columns()))
		for i, c := range r.Columns() {
			header[i] = c
		}
		fake.Data[r.Sheet()] = [][]interface{}{header}
	}
	fake.Data["Config"] = [][]interface{}{{"key", "value"}, {"regime", "new"}}
	fake.Data["Members"] = append(fake.Data["Members"], []interface{}{"m1", memberName})
	return tn, fake
}

func registryRepos(tn *tenant.Tenant) []store.AnyRepository {
	var out []store.AnyRepository
	for _, r := range tn.Repos.Registry {
		out = append(out, r)
	}
	return out
}

func getData(t *testing.T, h *api.Handler, req *http.Request) (int, models.Data) {
	t.Helper()
	rr := httptest.NewRecorder()
	h.GetData(rr, req)
	var d models.Data
	if rr.Code == http.StatusOK {
		if err := json.NewDecoder(rr.Body).Decode(&d); err != nil {
			t.Fatalf("decoding: %v", err)
		}
	}
	return rr.Code, d
}

func notDemo(*http.Request) bool { return false }

func TestGetData_Live_ReadsAllTabsInOneBatch(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	code, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(d.Members) != 1 || d.Members[0].Name != "Asha" || d.Config.Regime != "new" {
		t.Fatalf("unexpected data: members=%+v config=%+v", d.Members, d.Config)
	}
	if fake.Calls != 1 {
		t.Errorf("want 1 batched read, got %d read calls", fake.Calls)
	}
}

// A spreadsheet created before the FundHoldings tab existed (hosted
// households aren't re-provisioned) costs one retried batch, not a read per
// tab, and still loads.
func TestGetData_Live_MissingOptionalTabRetriesBatch(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	delete(fake.Data, "FundHoldings")
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	code, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if len(d.Members) != 1 || d.FundHoldings != nil {
		t.Fatalf("unexpected data: members=%+v fund_holdings=%+v", d.Members, d.FundHoldings)
	}
	if fake.Calls != 2 {
		t.Errorf("want 2 batched reads, got %d read calls", fake.Calls)
	}
}

// Imported holdings come back decoded from their compact sheet cell.
func TestGetData_Live_DecodesFundHoldings(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	fake.Data["FundHoldings"] = append(fake.Data["FundHoldings"], []interface{}{
		"fh-1", "Axis Focused Fund", "Axis Focused Fund", "Axis", "2026-10-31", "",
		`[["INE090A01021","ICICI Bank Limited","Banks",0.0863,"e"]]`, "2026-11-28",
	})
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	_, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if len(d.FundHoldings) != 1 {
		t.Fatalf("fund_holdings = %+v", d.FundHoldings)
	}
	f := d.FundHoldings[0]
	if f.Fund != "Axis Focused Fund" || f.AsOf != "2026-10-31" || len(f.Holdings) != 1 ||
		f.Holdings[0].ISIN != "INE090A01021" || f.Holdings[0].Weight != 0.0863 || f.Holdings[0].Kind != "equity" {
		t.Errorf("decoded = %+v", f)
	}
}

func TestGetData_Live_MissingTabFallsBackToPerTabReads(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	delete(fake.Data, "NPS") // e.g. an older sheet created before NPS existed
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	code, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if code != http.StatusOK || len(d.Members) != 1 || d.Config.Regime != "new" {
		t.Fatalf("missing tab should only empty that tab: status=%d members=%+v", code, d.Members)
	}
	if fake.Calls <= 1 {
		t.Errorf("expected per-tab fallback reads after the batch failed, got %d calls", fake.Calls)
	}
}

// householdResolver picks a tenant by request header — a stand-in for the
// hosted resolver, which will pick by session.
type householdResolver map[string]*tenant.Tenant

func (m householdResolver) Resolve(r *http.Request) (*tenant.Tenant, error) {
	if t, ok := m[r.Header.Get("X-Household")]; ok {
		return t, nil
	}
	return nil, errors.New("no household")
}

func TestHandler_RoutesEachRequestToItsTenant(t *testing.T) {
	a, fakeA := liveTenant(t, "a", "Asha")
	b, fakeB := liveTenant(t, "b", "Bharat")
	h := api.NewHandler(householdResolver{"a": a, "b": b}, false, notDemo)

	for id, want := range map[string]string{"a": "Asha", "b": "Bharat"} {
		req := httptest.NewRequest(http.MethodGet, "/api/data", nil)
		req.Header.Set("X-Household", id)
		if _, d := getData(t, h, req); len(d.Members) != 1 || d.Members[0].Name != want {
			t.Errorf("household %s: want member %s, got %+v", id, want, d.Members)
		}
	}

	// A write lands only in the requesting household's sheet.
	req := httptest.NewRequest(http.MethodPost, "/api/Members", strings.NewReader(`{"id":"m2","name":"Chitra"}`))
	req.Header.Set("X-Household", "b")
	rr := httptest.NewRecorder()
	h.Mutations(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("add: %d %s", rr.Code, rr.Body)
	}
	if len(fakeB.Data["Members"]) != 3 || len(fakeA.Data["Members"]) != 2 {
		t.Errorf("write leaked across tenants: a=%d rows, b=%d rows", len(fakeA.Data["Members"]), len(fakeB.Data["Members"]))
	}
}

func TestHandler_UnresolvableTenantIsRejected(t *testing.T) {
	h := api.NewHandler(householdResolver{}, false, notDemo)
	if code, _ := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil)); code != http.StatusUnauthorized {
		t.Errorf("GetData: want 401, got %d", code)
	}
	rr := httptest.NewRecorder()
	h.Mutations(rr, httptest.NewRequest(http.MethodPost, "/api/Members", strings.NewReader(`{}`)))
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("Mutations: want 401, got %d", rr.Code)
	}
}

func TestGetData_LiveMetalRatesReplaceSheetPrice(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	sheet := tn.Repos.Metals.Sheet()
	row := map[string]interface{}{"id": "g1", "type": "Gold", "grams": "10", "buy_rate": "9000", "today_price": "9500", "member": "m1"}
	silver := map[string]interface{}{"id": "s1", "type": "Silver", "grams": "100", "buy_rate": "90", "today_price": "95", "member": "m1"}
	for _, r := range []map[string]interface{}{row, silver} {
		var cells []interface{}
		for _, c := range tn.Repos.Metals.Columns() {
			v, ok := r[c]
			if !ok {
				v = ""
			}
			cells = append(cells, v)
		}
		fake.Data[sheet] = append(fake.Data[sheet], cells)
	}

	h := api.NewHandler(tenant.Single(tn), false, notDemo)
	rates := &models.MetalRates{Source: "IBJA", Date: "2026-11-13", Session: "PM", Gold: 13580.9, Silver: 178}
	h.SetMetalRates(func() *models.MetalRates { return rates })

	_, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if len(d.Metals) != 2 || d.Metals[0].TodayPrice != 13580.9 || d.Metals[1].TodayPrice != 178 {
		t.Fatalf("metals not repriced: %+v", d.Metals)
	}
	if d.MetalRates == nil || *d.MetalRates != *rates {
		t.Fatalf("metal_rates = %+v", d.MetalRates)
	}

	// Rates unavailable: the sheet's today_price stands and no rates are reported.
	h.SetMetalRates(func() *models.MetalRates { return nil })
	_, d = getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if d.Metals[0].TodayPrice != 9500 || d.MetalRates != nil {
		t.Fatalf("fallback: metals=%+v rates=%+v", d.Metals, d.MetalRates)
	}
}

// withFund gives the fake sheet one mutual fund so net worth isn't zero.
func withFund(fake *store.FakeSheetsAPI) {
	fake.Data["MF"] = append(fake.Data["MF"], []interface{}{"mf1", "Alpha Fund", "Direct", "", "m1", "1000", "1500", "0", "", "Equity"})
}

func historyRows(fake *store.FakeSheetsAPI) [][]interface{} { return fake.Data["History"][1:] }

func TestGetData_Live_SnapshotsHistoryWithBreakdown(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	withFund(fake)
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	_, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	rows := historyRows(fake)
	if len(rows) != 1 || len(d.History) != 1 {
		t.Fatalf("want one History row, sheet has %d, response %d", len(rows), len(d.History))
	}
	got := d.History[0]
	if got.Month != time.Now().Format("Jan 06") || got.Value != 1500 || got.MF != 1500 || got.Invested != 1000 {
		t.Errorf("snapshot = %+v", got)
	}
}

// A row this month written before the breakdown columns existed is filled
// in once, keeping its recorded total, rather than duplicated.
func TestGetData_Live_FillsInThisMonthsOldHistoryRow(t *testing.T) {
	tn, fake := liveTenant(t, "default", "Asha")
	withFund(fake)
	month := time.Now().Format("Jan 06")
	fake.Data["History"] = append(fake.Data["History"], []interface{}{month, "1400"})
	h := api.NewHandler(tenant.Single(tn), false, notDemo)

	_, d := getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	rows := historyRows(fake)
	if len(rows) != 1 {
		t.Fatalf("want the row updated in place, sheet has %d rows", len(rows))
	}
	if got := d.History[0]; got.Value != 1400 || got.MF != 1500 || got.Invested != 1000 {
		t.Errorf("filled row = %+v", got)
	}

	// Already filled in: a second load leaves it alone.
	before := len(fake.Data["History"][1])
	getData(t, h, httptest.NewRequest(http.MethodGet, "/api/data", nil))
	if len(historyRows(fake)) != 1 || len(fake.Data["History"][1]) != before {
		t.Error("a filled-in row should not be written again")
	}
}
