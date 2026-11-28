package models

// Data is the full payload returned by GET /api/data.
type Data struct {
	Members   []Member    `json:"members"`
	MF        []MFRow     `json:"mf"`
	Stocks    []Stock     `json:"stocks"`
	Metals    []Metal     `json:"metals"`
	Fixed     []Fixed     `json:"fixed"`
	Insurance []Insurance `json:"insurance"`
	Loans     []Loan      `json:"loans"`
	NPS       []NPS       `json:"nps"`
	SIPs      []SIP       `json:"sips"`
	Lumpsums  []Lumpsum   `json:"lumpsums"`
	History   []History   `json:"history"`
	Income    []Income    `json:"income"`
	Config    Config      `json:"config"`

	TaxRecommendations []TaxRecommendation `json:"tax_recommendations"`
	TaxRules           []TaxRuleSet        `json:"tax_rules"`

	// InvestRecommendations are the AI investment advisor's suggestions,
	// kept across runs so each new run can follow up on the last.
	InvestRecommendations []InvestRecommendation `json:"invest_recommendations"`

	// FundHoldings are mutual funds' published monthly portfolios, used for
	// the fund-overlap view. Imported by `go run ./cmd/holdings import`.
	FundHoldings []FundHoldings `json:"fund_holdings"`

	// Returns are computed at read time (ComputeReturns): one per holding,
	// plus each class's combined return per member and for the family.
	Returns      []HoldingReturn `json:"returns,omitempty"`
	ClassReturns []ClassReturn   `json:"class_returns,omitempty"`

	// MetalRates is set when Metals' TodayPrice was replaced by live rates.
	MetalRates *MetalRates `json:"metal_rates,omitempty"`
}

// MetalRates are published per-gram benchmark rates (999 purity, excl. GST).
type MetalRates struct {
	Source  string  `json:"source"`  // "IBJA"
	Date    string  `json:"date"`    // publication date, YYYY-MM-DD
	Session string  `json:"session"` // "AM" or "PM"
	Gold    float64 `json:"gold"`    // ₹ per gram
	Silver  float64 `json:"silver"`  // ₹ per gram
}

type Member struct {
	ID       string `json:"id"        sheet:"id"`
	Name     string `json:"name"      sheet:"name"`
	FullName string `json:"full_name" sheet:"full_name"`
	Relation string `json:"relation"  sheet:"relation"`
	Slab     int    `json:"slab"      sheet:"slab"`
	Color    string `json:"color"     sheet:"color"`
}

type MFRow struct {
	ID       string  `json:"id"       sheet:"id"`
	Name     string  `json:"name"     sheet:"name"`
	Plan     string  `json:"plan"     sheet:"plan"`
	Platform string  `json:"platform" sheet:"platform"`
	Member   string  `json:"member"   sheet:"member"`
	Invested float64 `json:"invested" sheet:"invested"`
	Current  float64 `json:"current"  sheet:"current"`
	SIP      float64 `json:"sip"      sheet:"sip"`
	Notes    string  `json:"notes"    sheet:"notes"`
	Category string  `json:"category" sheet:"category"` // Equity | Debt | ELSS | Hybrid | Other
}

type Stock struct {
	ID        string  `json:"id"         sheet:"id"`
	Name      string  `json:"name"       sheet:"name"`
	Ticker    string  `json:"ticker"     sheet:"ticker"`
	Qty       float64 `json:"qty"        sheet:"qty"`
	AvgPrice  float64 `json:"avg_price"  sheet:"avg_price"`
	LastPrice float64 `json:"last_price" sheet:"last_price"`
	Member    string  `json:"member"     sheet:"member"`
}

type Metal struct {
	ID            string  `json:"id"             sheet:"id"`
	Type          string  `json:"type"           sheet:"type"`
	DatePurchased string  `json:"date_purchased" sheet:"date_purchased"`
	Grams         float64 `json:"grams"          sheet:"grams"`
	BuyRate       float64 `json:"buy_rate"       sheet:"buy_rate"`
	TodayPrice    float64 `json:"today_price"    sheet:"today_price"`
	Place         string  `json:"place"          sheet:"place"`
	Member        string  `json:"member"         sheet:"member"`
}

type Fixed struct {
	ID           string  `json:"id"            sheet:"id"`
	Kind         string  `json:"kind"          sheet:"kind"`
	Name         string  `json:"name"          sheet:"name"`
	Member       string  `json:"member"        sheet:"member"`
	Principal    float64 `json:"principal"     sheet:"principal"`
	Rate         float64 `json:"rate"          sheet:"rate"`
	CurrentValue float64 `json:"current_value" sheet:"current_value"`
	Opened       string  `json:"opened"        sheet:"opened"`
	Matures      string  `json:"matures"       sheet:"matures"`
	Monthly      float64 `json:"monthly"       sheet:"monthly"`
	DocLink      string  `json:"doc_link"      sheet:"doc_link"`
}

type Insurance struct {
	ID       string  `json:"id"       sheet:"id"`
	Name     string  `json:"name"     sheet:"name"`
	Type     string  `json:"type"     sheet:"type"`
	Member   string  `json:"member"   sheet:"member"`
	Premium  float64 `json:"premium"  sheet:"premium"`
	Freq     string  `json:"freq"     sheet:"freq"`
	Paid     float64 `json:"paid"     sheet:"paid"`
	Value    float64 `json:"value"    sheet:"value"`
	Cover    float64 `json:"cover"    sheet:"cover"`
	Maturity int     `json:"maturity" sheet:"maturity"`
	DueDate  string  `json:"due_date" sheet:"due_date"` // anchor date (YYYY-MM-DD); month/day reused each cycle per Freq
	DocLink  string  `json:"doc_link" sheet:"doc_link"`
}

type Loan struct {
	ID           string  `json:"id"            sheet:"id"`
	Lender       string  `json:"lender"        sheet:"lender"`
	Type         string  `json:"type"          sheet:"type"`
	Member       string  `json:"member"        sheet:"member"`
	Principal    float64 `json:"principal"     sheet:"principal"`
	Outstanding  float64 `json:"outstanding"   sheet:"outstanding"`
	Rate         float64 `json:"rate"          sheet:"rate"`
	EMI          float64 `json:"emi"           sheet:"emi"`
	EMIDay       int     `json:"emi_day"       sheet:"emi_day"`
	Started      string  `json:"started"       sheet:"started"`
	TenureMonths int     `json:"tenure_months" sheet:"tenure_months"`
}

type SIP struct {
	ID        string  `json:"id"         sheet:"id"`
	Fund      string  `json:"fund"       sheet:"fund"`
	Member    string  `json:"member"     sheet:"member"`
	Amount    float64 `json:"amount"     sheet:"amount"`
	Day       int     `json:"day"        sheet:"day"`
	Status    string  `json:"status"     sheet:"status"`
	StartDate string  `json:"start_date" sheet:"start_date"`
	Platform  string  `json:"platform"   sheet:"platform"`
	Kind      string  `json:"kind"       sheet:"kind"`
}

type NPS struct {
	ID          string  `json:"id"           sheet:"id"`
	PRAN        string  `json:"pran"         sheet:"pran"`
	Member      string  `json:"member"       sheet:"member"`
	Tier        string  `json:"tier"         sheet:"tier"`
	AssetClass  string  `json:"asset_class"  sheet:"asset_class"`
	Scheme      string  `json:"scheme"       sheet:"scheme"`
	FundManager string  `json:"fund_manager" sheet:"fund_manager"`
	Units       float64 `json:"units"        sheet:"units"`
	NAV         float64 `json:"nav"          sheet:"nav"`
	Invested    float64 `json:"invested"     sheet:"invested"`
}

type Lumpsum struct {
	ID     string  `json:"id"     sheet:"id"`
	Fund   string  `json:"fund"   sheet:"fund"`
	Member string  `json:"member" sheet:"member"`
	Amount float64 `json:"amount" sheet:"amount"`
	Date   string  `json:"date"   sheet:"date"`
}

// History is one monthly net-worth snapshot, appended automatically the
// first time the data is read each month. Value is the net worth (assets
// minus loans). The breakdown columns were added in Nov 2026, so older rows
// carry only Month and Value (the rest read as 0, and Invested as 0 means
// "unknown").
type History struct {
	Month     string  `json:"month"     sheet:"month"`
	Value     float64 `json:"value"     sheet:"value"`
	Invested  float64 `json:"invested"  sheet:"invested"` // cost of the assets below
	MF        float64 `json:"mf"        sheet:"mf"`
	Stocks    float64 `json:"stocks"    sheet:"stocks"`
	Fixed     float64 `json:"fixed"     sheet:"fixed"`
	NPS       float64 `json:"nps"       sheet:"nps"`
	Insurance float64 `json:"insurance" sheet:"insurance"`
	Metals    float64 `json:"metals"    sheet:"metals"`
	Loans     float64 `json:"loans"     sheet:"loans"` // outstanding, positive
}

type Income struct {
	ID              string  `json:"id"               sheet:"id"`
	Source          string  `json:"source"           sheet:"source"`
	Type            string  `json:"type"             sheet:"type"`
	Period          string  `json:"period"           sheet:"period"`
	Gross           float64 `json:"gross"            sheet:"gross"`
	Net             float64 `json:"net"              sheet:"net"`
	PFDeduction     float64 `json:"pf_deduction"     sheet:"pf_deduction"`
	TaxDeduction    float64 `json:"tax_deduction"    sheet:"tax_deduction"`
	OtherDeductions float64 `json:"other_deductions" sheet:"other_deductions"`
	Notes           string  `json:"notes"            sheet:"notes"`
}

// TaxRecommendation is one AI-generated, persisted tax-saving suggestion.
// Regenerating fetches prior rows so the AI can review what it suggested
// last cycle (Status) instead of repeating stale advice; SupersededBy links
// a prior row forward to the item that replaced/evolved it.
type TaxRecommendation struct {
	ID                 string  `json:"id"                    sheet:"id"`
	GeneratedDate      string  `json:"generated_date"        sheet:"generated_date"` // YYYY-MM-DD
	FY                 string  `json:"fy"                    sheet:"fy"`             // "FY 2026-27"
	Regime             string  `json:"regime"                sheet:"regime"`         // "old" | "new"
	Category           string  `json:"category"               sheet:"category"`
	Headline           string  `json:"headline"               sheet:"headline"`
	SuggestedAmount    float64 `json:"suggested_amount"       sheet:"suggested_amount"`
	PotentialTaxSaving float64 `json:"potential_tax_saving"   sheet:"potential_tax_saving"`
	Rationale          string  `json:"rationale"              sheet:"rationale"`
	Status             string  `json:"status"                 sheet:"status"` // "new" | "actioned" | "dismissed"
	SupersededBy       string  `json:"superseded_by"          sheet:"superseded_by"`
}

// InvestRecommendation is one AI-generated investment suggestion. Like
// TaxRecommendation, regenerating reads the last run's rows (and their
// Status) so the advisor follows up rather than repeating itself;
// SupersededBy links an old row to the one that replaced it. Every number
// in it comes from InvestFacts, never from the model's own knowledge.
type InvestRecommendation struct {
	ID            string  `json:"id"             sheet:"id"`
	GeneratedDate string  `json:"generated_date" sheet:"generated_date"` // YYYY-MM-DD
	Category      string  `json:"category"       sheet:"category"`
	Headline      string  `json:"headline"       sheet:"headline"`
	From          string  `json:"from"           sheet:"from"` // what to move or change (one of the user's holdings), may be blank
	To            string  `json:"to"             sheet:"to"`   // where it goes, as a kind of instrument, may be blank
	Amount        float64 `json:"amount"         sheet:"amount"`
	Rationale     string  `json:"rationale"      sheet:"rationale"`
	Risks         string  `json:"risks"          sheet:"risks"`
	FactsUsed     string  `json:"facts_used"     sheet:"facts_used"`
	Status        string  `json:"status"         sheet:"status"` // new | actioned | dismissed
	SupersededBy  string  `json:"superseded_by"  sheet:"superseded_by"`
}

// FundHoldings is one fund's monthly portfolio disclosure, one sheet row
// per fund. Fund matches an MFRow.Name. The holdings themselves are stored
// as compact JSON in a single cell (see holdings.Encode) so importing a fund
// is one row write, not one per stock; Holdings is decoded from it on read.
type FundHoldings struct {
	ID           string    `json:"id"       sheet:"id"`
	Fund         string    `json:"fund"     sheet:"fund"`   // MFRow.Name this portfolio belongs to
	Scheme       string    `json:"scheme"   sheet:"scheme"` // scheme name as the AMC publishes it
	AMC          string    `json:"amc"      sheet:"amc"`
	AsOf         string    `json:"as_of"    sheet:"as_of"` // portfolio date, YYYY-MM-DD
	Source       string    `json:"source"   sheet:"source"`
	HoldingsJSON string    `json:"-"        sheet:"holdings"`
	Updated      string    `json:"updated"  sheet:"updated"` // YYYY-MM-DD
	Holdings     []Holding `json:"holdings"`
}

// Holding is one security in a fund's portfolio. Weight is a fraction of
// the fund's net assets (0.0749 = 7.49%). Kind is the portfolio section:
// "equity" (Indian listed), "foreign", "reit" or "hedged" (arbitrage
// positions, which aren't real stock exposure). Debt and cash rows aren't
// kept.
type Holding struct {
	ISIN   string  `json:"isin"`
	Name   string  `json:"name"`
	Sector string  `json:"sector"`
	Weight float64 `json:"weight"`
	Kind   string  `json:"kind"`
}

// Config is read via parseConfig from a key-value sheet — no sheet tags needed.
type Config struct {
	GrossIncome          float64 `json:"gross_income"`
	Regime               string  `json:"regime"`
	CapitalGainsThisYear float64 `json:"capital_gains_this_year"`
	ShiftedToParents     float64 `json:"shifted_to_parents"`
	SurchargeFrom        float64 `json:"surcharge_from"`
	NextSurchargeAt      float64 `json:"next_surcharge_at"`
	ParentsCapacityMom   float64 `json:"parents_capacity_mom"`
	ParentsCapacityDad   float64 `json:"parents_capacity_dad"`
	Deduction80C         float64 `json:"deduction_80c"`
	Deduction80D         float64 `json:"deduction_80d"`
	OtherDeductions      float64 `json:"other_deductions"`
	SavedByFiling        float64 `json:"saved_by_filing"`
}

// ShareRecipient is a family member enrolled to view the read-only family
// report via a secret link + authenticator-app (TOTP) code. TokenHash and
// SecretEnc are never serialised to clients — the raw link token is never
// stored at all, and the TOTP secret is AES-GCM encrypted at rest so read
// access to the Sheet alone can't be used to mint codes.
type ShareRecipient struct {
	ID             string `json:"id"        sheet:"id"`
	Name           string `json:"name"      sheet:"name"`
	Relation       string `json:"relation"  sheet:"relation"`
	TokenHash      string `json:"-"         sheet:"token_hash"`
	SecretEnc      string `json:"-"         sheet:"totp_secret_enc"`
	Expires        string `json:"expires"   sheet:"expires"` // YYYY-MM-DD, "" = never
	Revoked        string `json:"-"         sheet:"revoked"` // "true" | ""
	FailedAttempts int    `json:"-"         sheet:"failed_attempts"`
	LockedUntil    string `json:"-"         sheet:"locked_until"`   // RFC 3339, "" = not locked
	LastTOTPStep   int    `json:"-"         sheet:"last_totp_step"` // replay protection
	Created        string `json:"created"   sheet:"created"`        // RFC 3339
}

// ShareAccess is one entry in the family-share access log.
type ShareAccess struct {
	ID        string `json:"id"         sheet:"id"`
	ShareID   string `json:"share_id"   sheet:"share_id"`
	At        string `json:"at"         sheet:"at"`    // RFC 3339
	Event     string `json:"event"      sheet:"event"` // verified | bad_code | locked | denied | viewed | pdf
	IP        string `json:"ip"         sheet:"ip"`
	UserAgent string `json:"user_agent" sheet:"user_agent"`
}
