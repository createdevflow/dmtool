// Package sensor holds Semrush Sensor analog plan limits and honest reports.
package sensor

import "backend/internal/models"

// Limits maps Semrush Sensor access onto DMTool plans.
// Market 0–10 is never produced. Personal Score analog is local Position Tracking.
//
//	free        → Free — 10 keyword rows, no CSV
//	pro_monthly → SEO — 50 rows
//	pro_yearly  → Pro+ — 100 rows
//	admin role  → Advanced — 200 rows
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
}

// ForPlan returns Sensor analog caps.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return Limits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), RequestsPerDay: 10000, ResultsPerReport: 200, ExportCSV: true}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{PlanLabel: "Pro+", PlanCode: planCode, RequestsPerDay: 5000, ResultsPerReport: 100, ExportCSV: true}
	case models.PlanCodeProMonthly:
		return Limits{PlanLabel: "SEO", PlanCode: planCode, RequestsPerDay: 3000, ResultsPerReport: 50, ExportCSV: true}
	default:
		return Limits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, RequestsPerDay: 10, ResultsPerReport: 10, ExportCSV: false}
	}
}

func planOrFree(code string) string {
	if code == "" {
		return models.PlanCodeFree
	}
	return code
}
