// Package keywordoverview holds Semrush-aligned Keyword Overview plan limits and reports.
package keywordoverview

import "backend/internal/models"

// Limits mirrors Semrush Keyword Overview caps by plan.
//
//	free        → no SEO Toolkit — 10 requests/day, bulk 10
//	pro_monthly → SEO / Pro — 3,000/day, bulk 30 (Labs batch cap)
//	pro_yearly  → Pro+ / Guru — 5,000/day + historical date picker (still no 2012 archive)
//	admin       → Advanced / Business — 10,000/day
type Limits struct {
	PlanLabel      string `json:"plan_label"`
	PlanCode       string `json:"plan_code"`
	RequestsPerDay int    `json:"requests_per_day"`
	BulkMax        int    `json:"bulk_max"`
	Historical     bool   `json:"historical"`
	ExportCSV      bool   `json:"export_csv"`
	Personalized   bool   `json:"personalized"`
}

// ForPlan returns Semrush-equivalent Keyword Overview limits.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return advancedLimits(planCode)
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:      "Pro+",
			PlanCode:       planCode,
			RequestsPerDay: 5000,
			BulkMax:        30,
			Historical:     true,
			ExportCSV:      true,
			Personalized:   false,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:      "SEO",
			PlanCode:       planCode,
			RequestsPerDay: 3000,
			BulkMax:        30,
			Historical:     false,
			ExportCSV:      true,
			Personalized:   false,
		}
	default:
		return Limits{
			PlanLabel:      "Free",
			PlanCode:       models.PlanCodeFree,
			RequestsPerDay: 10,
			BulkMax:        10,
			Historical:     false,
			ExportCSV:      true,
			Personalized:   false,
		}
	}
}

func advancedLimits(planCode string) Limits {
	if planCode == "" {
		planCode = models.PlanCodeFree
	}
	return Limits{
		PlanLabel:      "Advanced",
		PlanCode:       planCode,
		RequestsPerDay: 10000,
		BulkMax:        30,
		Historical:     true,
		ExportCSV:      true,
		Personalized:   false,
	}
}
