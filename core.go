package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"
)

type Revenue struct {
	Month  string  `json:"month"`
	Amount float64 `json:"amount"`
}
type MEIInput struct {
	BusinessName string    `json:"business_name"`
	Reference    string    `json:"reference_date"`
	Activity     string    `json:"activity"`
	Employees    int       `json:"employees"`
	DASAmount    float64   `json:"das_amount"`
	AnnualCap    float64   `json:"annual_cap"`
	Revenues     []Revenue `json:"monthly_revenues"`
	PaidMonths   []string  `json:"das_paid_months"`
	DASNFiled    bool      `json:"dasn_filed_for_previous_year"`
}
type Obligation struct {
	Kind   string  `json:"kind"`
	Period string  `json:"period"`
	Due    string  `json:"due"`
	Status string  `json:"status"`
	Amount float64 `json:"amount,omitempty"`
}

func demoInput() MEIInput {
	rev := []Revenue{}
	vals := []float64{4200, 4550, 5100, 4980, 5400, 5750, 6100, 5980, 6300, 6650, 6900}
	for i, v := range vals {
		rev = append(rev, Revenue{Month: fmt.Sprintf("2026-%02d", i+1), Amount: v})
	}
	paid := []string{}
	for m := 1; m <= 10; m++ {
		paid = append(paid, fmt.Sprintf("2026-%02d", m))
	}
	return MEIInput{BusinessName: "Loja Verde da Ana (fictional)", Reference: "2026-12-18",
		Activity: "commerce", Employees: 0, DASAmount: 75.90, AnnualCap: 81000,
		Revenues: rev, PaidMonths: paid, DASNFiled: true}
}

func statusFor(due, ref time.Time, paid bool) string {
	if paid {
		return "paid"
	}
	if due.Before(ref) {
		return "overdue"
	}
	if due.Sub(ref) <= 15*24*time.Hour {
		return "due_soon"
	}
	return "upcoming"
}

// Plan builds the obligations calendar. Amounts/cap are user-provided;
// official values change and must be confirmed in official channels.
func Plan(in MEIInput) (Result, error) {
	ref, err := time.Parse("2006-01-02", in.Reference)
	if err != nil {
		return Result{}, fmt.Errorf("reference_date must be YYYY-MM-DD")
	}
	if in.Activity != "commerce" && in.Activity != "services" && in.Activity != "both" {
		return Result{}, fmt.Errorf("activity must be commerce, services or both")
	}
	if in.Employees < 0 || in.Employees > 1 {
		return Result{}, fmt.Errorf("employees must be 0 or 1 for a MEI plan")
	}
	if in.DASAmount < 0 || in.AnnualCap <= 0 {
		return Result{}, fmt.Errorf("das_amount must be >= 0 and annual_cap > 0 (values you provide; confirm current official ones)")
	}
	paid := map[string]bool{}
	for _, m := range in.PaidMonths {
		paid[m] = true
	}
	ytd, months := 0.0, 0
	for _, r := range in.Revenues {
		if r.Amount < 0 {
			return Result{}, fmt.Errorf("revenue for %s is negative", r.Month)
		}
		if len(r.Month) == 7 && r.Month[:4] == fmt.Sprintf("%d", ref.Year()) {
			ytd += r.Amount
			months++
		}
	}
	var obs []Obligation
	// DAS due day 20 for the competence months around the reference date.
	for off := -2; off <= 2; off++ {
		due := time.Date(ref.Year(), ref.Month()+time.Month(off), 20, 0, 0, 0, 0, time.UTC)
		period := due.Format("2006-01")
		obs = append(obs, Obligation{Kind: "das", Period: period, Due: due.Format("2006-01-02"),
			Status: statusFor(due, ref, paid[period]), Amount: in.DASAmount})
	}
	// Monthly revenue report for the previous month, by day 20.
	repDue := time.Date(ref.Year(), ref.Month(), 20, 0, 0, 0, 0, time.UTC)
	obs = append(obs, Obligation{Kind: "report", Period: ref.AddDate(0, -1, 0).Format("2006-01"),
		Due: repDue.Format("2006-01-02"), Status: statusFor(repDue, ref, false)})
	// Annual DASN-SIMEI by May 31 (next occurrence).
	dasn := time.Date(ref.Year(), 5, 31, 0, 0, 0, 0, time.UTC)
	if dasn.Before(ref) {
		dasn = time.Date(ref.Year()+1, 5, 31, 0, 0, 0, 0, time.UTC)
	}
	obs = append(obs, Obligation{Kind: "dasn", Period: fmt.Sprintf("%d", dasn.Year()-1),
		Due: dasn.Format("2006-01-02"), Status: statusFor(dasn, ref, false)})
	sort.SliceStable(obs, func(i, j int) bool { return obs[i].Due < obs[j].Due })

	capPct := ytd / in.AnnualCap * 100
	avg := 0.0
	if months > 0 {
		avg = ytd / float64(months)
	}
	remaining := 12 - months
	projected := ytd + avg*float64(remaining)
	overdue, next := 0, ""
	for _, o := range obs {
		if o.Status == "overdue" {
			overdue++
		}
		if next == "" && o.Status != "paid" && o.Status != "overdue" {
			next = o.Due
		}
	}
	if next == "" {
		next = "—"
	}
	items := []Item{}
	for _, o := range obs {
		val := o.Due
		if o.Kind == "das" {
			val = fmt.Sprintf("%s · R$ %.2f", o.Due, o.Amount)
		}
		pct := map[string]float64{"paid": 100, "overdue": 100, "due_soon": 70, "upcoming": 35}[o.Status]
		items = append(items, Item{Label: o.Kind + " " + o.Period, TagKey: o.Status, Value: val,
			Note: o.Kind, Pct: pct})
	}
	actions := []string{"keep_report", "file_dasn", "verify_official"}
	if overdue > 0 {
		actions = append([]string{"pay_das"}, actions...)
	}
	if capPct >= 80 || projected > in.AnnualCap {
		actions = append(actions, "check_cap")
	}
	if in.Employees > 0 {
		actions = append(actions, "employee_duties")
	}
	summary := fmt.Sprintf("%s · revenue YTD R$ %.2f of cap R$ %.2f (%.1f%%) · projected R$ %.2f · %d overdue · next %s",
		in.BusinessName, ytd, in.AnnualCap, capPct, projected, overdue, next)
	return Result{
		KPIs: []KPI{{"k_cap", fmt.Sprintf("%.1f%%", capPct)}, {"k_ytd", fmt.Sprintf("R$ %.0f", ytd)},
			{"k_overdue", fmt.Sprintf("%d", overdue)}, {"k_next", next}},
		Items: items, Actions: actions, Summary: summary,
		Details: map[string]any{"obligations": obs, "revenue_ytd": math.Round(ytd*100) / 100,
			"cap_pct": math.Round(capPct*10) / 10, "projected_year_end": math.Round(projected*100) / 100,
			"monthly_average": math.Round(avg*100) / 100},
	}, nil
}

func AnalyzeJSON(raw []byte) (Result, error) {
	var in MEIInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return Result{}, fmt.Errorf("invalid JSON: %w", err)
	}
	return Plan(in)
}
func DemoResult() (Result, error) { return Plan(demoInput()) }
func ChartItems() []ChartItem {
	out := []ChartItem{}
	for _, r := range demoInput().Revenues {
		out = append(out, ChartItem{Label: r.Month, Value: r.Amount, Text: fmt.Sprintf("R$ %.0f", r.Amount)})
	}
	return out
}
