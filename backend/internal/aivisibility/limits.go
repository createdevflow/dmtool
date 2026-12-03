// Package aivisibility holds Semrush-aligned AI Visibility Toolkit extras
// (Prompt Research and Brand Performance). AI Visibility and AI Visibility
// Gap stay on the existing SEO handlers.
package aivisibility

import "backend/internal/models"

// Limits mirrors Semrush AI Visibility Toolkit extras by plan.
//
//	free        → no toolkit — 10/day, 10 rows, no CSV
//	pro_monthly → SEO / Pro — 3,000/day
//	pro_yearly  → Pro+ / Guru — 5,000/day
//	admin       → Advanced / Business — 10,000/day
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
	BrandPerformance bool   `json:"brand_performance"`
}

// ForPlan returns extras caps. Brand Performance UI is on every paid plan;
// sentiment and share of voice stay Not implemented regardless of plan.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return Limits{
			PlanLabel:        "Advanced",
			PlanCode:         planOrFree(planCode),
			RequestsPerDay:   10000,
			ResultsPerReport: 200,
			ExportCSV:        true,
			BrandPerformance: true,
		}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:        "Pro+",
			PlanCode:         planCode,
			RequestsPerDay:   5000,
			ResultsPerReport: 100,
			ExportCSV:        true,
			BrandPerformance: true,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:        "SEO",
			PlanCode:         planCode,
			RequestsPerDay:   3000,
			ResultsPerReport: 50,
			ExportCSV:        true,
			BrandPerformance: true,
		}
	default:
		return Limits{
			PlanLabel:        "Free",
			PlanCode:         models.PlanCodeFree,
			RequestsPerDay:   10,
			ResultsPerReport: 10,
			ExportCSV:        false,
			BrandPerformance: true,
		}
	}
}

func planOrFree(planCode string) string {
	if planCode == "" {
		return models.PlanCodeFree
	}
	return planCode
}
