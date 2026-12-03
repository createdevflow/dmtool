// Package contenttoolkit holds Semrush-aligned Content Toolkit extras
// (Dashboard, Topic Finder, SEO Brief, AI Article, Optimizer, Repurpose, My Content).
// SEO Content Ideas (Topic Research, SEO Content Template, SEO Writing Assistant)
// stay on the existing SEO handlers.
package contenttoolkit

import "backend/internal/models"

// Limits mirrors a single Content Base-style add-on mapped onto DMTool plans.
//
//	free        → 10/day, 10 rows, no CSV, 2 LLM drafts/day
//	pro_monthly → SEO — 50/day
//	pro_yearly  → Pro+ — 100/day
//	admin       → Advanced — 200/day
type Limits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	LLMDraftsPerDay  int    `json:"llm_drafts_per_day"`
	ExportCSV        bool   `json:"export_csv"`
}

// ForPlan returns Content Toolkit caps. The rail is on every plan; LLM
// drafts stay locked when no key is configured.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return Limits{
			PlanLabel:        "Advanced",
			PlanCode:         planOrFree(planCode),
			RequestsPerDay:   200,
			ResultsPerReport: 50,
			LLMDraftsPerDay:  50,
			ExportCSV:        true,
		}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel:        "Pro+",
			PlanCode:         planCode,
			RequestsPerDay:   100,
			ResultsPerReport: 50,
			LLMDraftsPerDay:  20,
			ExportCSV:        true,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel:        "SEO",
			PlanCode:         planCode,
			RequestsPerDay:   50,
			ResultsPerReport: 30,
			LLMDraftsPerDay:  10,
			ExportCSV:        true,
		}
	default:
		return Limits{
			PlanLabel:        "Free",
			PlanCode:         models.PlanCodeFree,
			RequestsPerDay:   10,
			ResultsPerReport: 10,
			LLMDraftsPerDay:  2,
			ExportCSV:        false,
		}
	}
}

func planOrFree(planCode string) string {
	if planCode == "" {
		return models.PlanCodeFree
	}
	return planCode
}
