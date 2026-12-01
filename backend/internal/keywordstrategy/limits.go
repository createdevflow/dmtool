// Package keywordstrategy holds Semrush-aligned Keyword Strategy Builder plan limits and reports.
package keywordstrategy

import "backend/internal/models"

// Limits mirrors Semrush Keyword Strategy Builder caps by plan.
// ResultsPerList is the Labs fetch cap we actually request (not Semrush's 10k analysis).
//
//	free        → no SEO Toolkit — 0 structuring actions, 0 refreshes, locked Create
//	pro_monthly → SEO / Pro — 10 actions/month, 250 refreshes
//	pro_yearly  → Pro+ / Guru — 30 actions/month, 1,000 refreshes
//	admin       → Advanced / Business — 50 actions/month, 5,000 refreshes
type Limits struct {
	PlanLabel         string `json:"plan_label"`
	PlanCode          string `json:"plan_code"`
	ActionsPerMonth   int    `json:"actions_per_month"`
	RefreshesPerMonth int    `json:"refreshes_per_month"`
	ResultsPerList    int    `json:"results_per_list"`
	SeedsMax          int    `json:"seeds_max"`
	ExportCSV         bool   `json:"export_csv"`
}

// ForPlan returns Semrush-equivalent Keyword Strategy Builder limits.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return advancedLimits(planCode)
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:         "Pro+",
			PlanCode:          planCode,
			ActionsPerMonth:   30,
			RefreshesPerMonth: 1000,
			ResultsPerList:    50,
			SeedsMax:          5,
			ExportCSV:         true,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:         "SEO",
			PlanCode:          planCode,
			ActionsPerMonth:   10,
			RefreshesPerMonth: 250,
			ResultsPerList:    50,
			SeedsMax:          5,
			ExportCSV:         true,
		}
	default:
		return Limits{
			PlanLabel:         "Free",
			PlanCode:          models.PlanCodeFree,
			ActionsPerMonth:   0,
			RefreshesPerMonth: 0,
			ResultsPerList:    0,
			SeedsMax:          5,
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
		ActionsPerMonth:   50,
		RefreshesPerMonth: 5000,
		ResultsPerList:    50,
		SeedsMax:          5,
		ExportCSV:         true,
	}
}
