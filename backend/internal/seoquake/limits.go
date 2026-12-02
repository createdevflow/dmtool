// Package seoquake holds the in-app page inspector analog of SEOquake.
package seoquake

import "backend/internal/models"

// Limits maps SEOquake-style page inspect caps onto DMTool plans.
// This is not the Chrome extension.
//
//	free        → Free — 10 requests/day, 10 density/link rows
//	pro_monthly → SEO — 3,000/day, 50 rows
//	pro_yearly  → Pro+ — 5,000/day, 100 rows
//	admin role  → Advanced — 10,000/day, 200 rows
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
}

// ForPlan returns page-inspector caps.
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
