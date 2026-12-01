// Package savedkeywords holds Semrush-aligned Saved Keywords plan limits and reports.
package savedkeywords

import "backend/internal/models"

// Limits mirrors Semrush Saved Keywords caps by plan.
// KeywordsPerAdd is the Labs fetch we actually run per Add (not Semrush's 5,000-row live index).
// ListCapacity is how many keywords we store on one list.
//
//	free        → 10 adds/day, 10 keywords/add, 0 metric refreshes, export off
//	pro_monthly → SEO / Pro — 3,000/day, 30/add, 250 refreshes
//	pro_yearly  → Pro+ / Guru — 5,000/day, 30/add, 1,000 refreshes
//	admin       → Advanced / Business — 10,000/day, 30/add, 5,000 refreshes
type Limits struct {
	PlanLabel         string `json:"plan_label"`
	PlanCode          string `json:"plan_code"`
	AddsPerDay        int    `json:"adds_per_day"`
	KeywordsPerAdd    int    `json:"keywords_per_add"`
	ListCapacity      int    `json:"list_capacity"`
	RefreshesPerMonth int    `json:"refreshes_per_month"`
	ExportCSV         bool   `json:"export_csv"`
}

// ForPlan returns Semrush-equivalent Saved Keywords limits.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return advancedLimits(planCode)
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:         "Pro+",
			PlanCode:          planCode,
			AddsPerDay:        5000,
			KeywordsPerAdd:    30,
			ListCapacity:      5000,
			RefreshesPerMonth: 1000,
			ExportCSV:         true,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:         "SEO",
			PlanCode:          planCode,
			AddsPerDay:        3000,
			KeywordsPerAdd:    30,
			ListCapacity:      5000,
			RefreshesPerMonth: 250,
			ExportCSV:         true,
		}
	default:
		return Limits{
			PlanLabel:         "Free",
			PlanCode:          models.PlanCodeFree,
			AddsPerDay:        10,
			KeywordsPerAdd:    10,
			ListCapacity:      5000,
			RefreshesPerMonth: 0,
			ExportCSV:         false,
		}
	}
}

func advancedLimits(planCode string) Limits {
	if planCode == "" {
		planCode = models.PlanCodeFree
	}
	return Limits{
		PlanLabel:         "Advanced",
		PlanCode:          planCode,
		AddsPerDay:        10000,
		KeywordsPerAdd:    30,
		ListCapacity:      5000,
		RefreshesPerMonth: 5000,
		ExportCSV:         true,
	}
}
