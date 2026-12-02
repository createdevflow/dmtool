// Package domainrank holds the Semrush Rank analog: Labs ETV lookup and user-list ranking.
package domainrank

import "backend/internal/models"

// Limits maps Semrush Rank toolkit caps onto DMTool plans.
// There is no global top-N leaderboard. Semrush Rank ordinal is never invented.
//
//	free        → Free — 10 requests/day, 10 list rows
//	pro_monthly → SEO — 3,000/day, 50 rows
//	pro_yearly  → Pro+ — 5,000/day, 100 rows
//	admin role  → Advanced — 10,000/day, 200 rows
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
	BulkTargets      int    `json:"bulk_targets"`
}

// ForPlan returns Domain Rank caps.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return Limits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), RequestsPerDay: 10000, ResultsPerReport: 200, ExportCSV: true, BulkTargets: 200}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{PlanLabel: "Pro+", PlanCode: planCode, RequestsPerDay: 5000, ResultsPerReport: 100, ExportCSV: true, BulkTargets: 100}
	case models.PlanCodeProMonthly:
		return Limits{PlanLabel: "SEO", PlanCode: planCode, RequestsPerDay: 3000, ResultsPerReport: 50, ExportCSV: true, BulkTargets: 50}
	default:
		return Limits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, RequestsPerDay: 10, ResultsPerReport: 10, ExportCSV: false, BulkTargets: 10}
	}
}

func planOrFree(code string) string {
	if code == "" {
		return models.PlanCodeFree
	}
	return code
}
