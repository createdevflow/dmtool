// Package toppages holds Semrush-aligned Organic Rankings Pages / Top Pages
// plan limits and reports.
package toppages

import "backend/internal/models"

// Limits mirrors Semrush Organic Rankings Pages caps by plan.
// ResultsPerReport is the Labs fetch cap we actually request (not Semrush's 10k–50k index).
//
//	free        → no SEO Toolkit — 10/day, 10 rows, no export
//	pro_monthly → SEO / Pro — 3,000/day
//	pro_yearly  → Pro+ / Guru — 5,000/day + historical flag (still not implemented)
//	admin       → Advanced / Business — 10,000/day
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	Historical       bool   `json:"historical"`
	ExportCSV        bool   `json:"export_csv"`
	SubfolderURL     bool   `json:"subfolder_url_scope"`
}

// ForPlan returns Semrush-equivalent Top Pages limits.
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
			ResultsPerReport: 50,
			Historical:       true,
			ExportCSV:        true,
			SubfolderURL:     false,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:        "SEO",
			PlanCode:         planCode,
			RequestsPerDay:   3000,
			ResultsPerReport: 50,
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
			Historical:       false,
			ExportCSV:        false,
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
		ResultsPerReport: 50,
		Historical:       true,
		ExportCSV:        true,
		SubfolderURL:     false,
	}
}
