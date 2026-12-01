// Package keywordmagic holds Semrush-aligned Keyword Magic Tool plan limits and reports.
package keywordmagic

import "backend/internal/models"

// Limits mirrors Semrush Keyword Magic Tool caps by plan.
// ResultsPerReport is the Labs fetch cap we actually request (not Semrush's 10k–50k index).
//
//	free        → no SEO Toolkit — 10/day, 10/hour, 10 rows, no export
//	pro_monthly → SEO / Pro — 3,000/day, 100/hour
//	pro_yearly  → Pro+ / Guru — 5,000/day, 100/hour
//	admin       → Advanced / Business — 10,000/day, 100/hour
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	SeedsPerHour     int    `json:"seeds_per_hour"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
	Personalized     bool   `json:"personalized"`
}

// ForPlan returns Semrush-equivalent Keyword Magic Tool limits.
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
			SeedsPerHour:     100,
			ResultsPerReport: 50,
			ExportCSV:        true,
			Personalized:     false,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:        "SEO",
			PlanCode:         planCode,
			RequestsPerDay:   3000,
			SeedsPerHour:     100,
			ResultsPerReport: 50,
			ExportCSV:        true,
			Personalized:     false,
		}
	default:
		return Limits{
			PlanLabel:        "Free",
			PlanCode:         models.PlanCodeFree,
			RequestsPerDay:   10,
			SeedsPerHour:     10,
			ResultsPerReport: 10,
			ExportCSV:        false,
			Personalized:     false,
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
		SeedsPerHour:     100,
		ResultsPerReport: 50,
		ExportCSV:        true,
		Personalized:     false,
	}
}
