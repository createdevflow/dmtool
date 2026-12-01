// Package organicrankings holds Semrush-aligned Organic Rankings plan limits and reports.
package organicrankings

import "backend/internal/models"

// Limits mirrors Semrush Organic Rankings caps by plan.
// Mapped onto DMTool plans:
//
//	free        → Semrush Free (no SEO Toolkit) — 10 requests/day, 10 rows
//	pro_monthly → Semrush SEO / Pro — 3,000/day
//	pro_yearly  → Semrush Pro+ / Guru — 5,000/day + Topics tab
//	admin role  → Semrush Advanced / Business — 10,000/day + Topics tab
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	Topics           bool   `json:"topics"`
	Historical       bool   `json:"historical"`
	ExportCSV        bool   `json:"export_csv"`
	SubfolderURL     bool   `json:"subfolder_url_scope"`
}

// ForPlan returns Semrush-equivalent Organic Rankings limits.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return advancedLimits(planCode)
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:        "Pro+",
			PlanCode:         planCode,
			RequestsPerDay:   5000,
			ResultsPerReport: 10000,
			Topics:           true,
			Historical:       true,
			ExportCSV:        true,
			SubfolderURL:     false,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:        "SEO",
			PlanCode:         planCode,
			RequestsPerDay:   3000,
			ResultsPerReport: 10000,
			Topics:           false,
			Historical:       false,
			ExportCSV:        true,
			SubfolderURL:     false,
		}
	default:
		return Limits{
			PlanLabel:        "Free",
			PlanCode:         models.PlanCodeFree,
			RequestsPerDay:   10,
			ResultsPerReport: 10,
			Topics:           false,
			Historical:       false,
			ExportCSV:        true,
			SubfolderURL:     false,
		}
	}
}

func advancedLimits(planCode string) Limits {
	if planCode == "" {
		planCode = models.PlanCodeFree
	}
	return Limits{
		PlanLabel:        "Advanced",
		PlanCode:         planCode,
		RequestsPerDay:   10000,
		ResultsPerReport: 10000,
		Topics:           true,
		Historical:       true,
		ExportCSV:        true,
		SubfolderURL:     false,
	}
}
