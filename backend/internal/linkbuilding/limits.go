// Package linkbuilding holds Semrush-aligned Link Building plan limits and reports.
package linkbuilding

import "backend/internal/models"

// AnalyticsLimits mirrors Semrush Backlink Analytics (SEO Toolkit) caps.
// Mapped onto DMTool plans:
//
//	free        → Semrush without toolkit — 10 requests/day, 10 rows
//	pro_monthly → Semrush SEO / Pro — 3,000/day
//	pro_yearly  → Semrush Pro+ / Guru — 5,000/day + full network graph flag
//	admin role  → Semrush Advanced / Business — 10,000/day
//
// ResultsPerReport is the DataForSEO fetch cap we run (not Semrush 10k/30k/50k).
type AnalyticsLimits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	NetworkGraphFull bool   `json:"network_graph_full"`
	ExportCSV        bool   `json:"export_csv"`
	BulkTargets      int    `json:"bulk_targets"`
}

// ReferringLimits mirrors the Referring Domains report (same toolkit as Analytics).
type ReferringLimits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	RequestsPerDay   int    `json:"requests_per_day"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
}

// AuditLimits mirrors Semrush Backlink Audit.
// Free may re-run once per 7 days. Paid is unlimited re-runs.
// Target Pages and Lost & Found stay paid-only, matching Semrush.
type AuditLimits struct {
	PlanLabel    string `json:"plan_label"`
	PlanCode     string `json:"plan_code"`
	RerunDays    int    `json:"rerun_days"`
	UnlimitedRun bool   `json:"unlimited_run"`
	TargetPages  bool   `json:"target_pages"`
	LostFound    bool   `json:"lost_found"`
	ExportCSV    bool   `json:"export_csv"`
	AutoRecrawl  bool   `json:"auto_recrawl"`
}

func analyticsForPlan(planCode string, isAdmin bool) AnalyticsLimits {
	if isAdmin {
		return AnalyticsLimits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), RequestsPerDay: 10000, ResultsPerReport: 200, NetworkGraphFull: true, ExportCSV: true, BulkTargets: 200}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return AnalyticsLimits{PlanLabel: "Pro+", PlanCode: planCode, RequestsPerDay: 5000, ResultsPerReport: 100, NetworkGraphFull: true, ExportCSV: true, BulkTargets: 200}
	case models.PlanCodeProMonthly:
		return AnalyticsLimits{PlanLabel: "SEO", PlanCode: planCode, RequestsPerDay: 3000, ResultsPerReport: 50, NetworkGraphFull: true, ExportCSV: true, BulkTargets: 50}
	default:
		return AnalyticsLimits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, RequestsPerDay: 10, ResultsPerReport: 10, NetworkGraphFull: false, ExportCSV: false, BulkTargets: 10}
	}
}

func referringForPlan(planCode string, isAdmin bool) ReferringLimits {
	a := analyticsForPlan(planCode, isAdmin)
	return ReferringLimits{
		PlanLabel:        a.PlanLabel,
		PlanCode:         a.PlanCode,
		RequestsPerDay:   a.RequestsPerDay,
		ResultsPerReport: a.ResultsPerReport,
		ExportCSV:        a.ExportCSV,
	}
}

func auditForPlan(planCode string, isAdmin bool) AuditLimits {
	if isAdmin {
		return AuditLimits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), RerunDays: 0, UnlimitedRun: true, TargetPages: true, LostFound: true, ExportCSV: true, AutoRecrawl: true}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return AuditLimits{PlanLabel: "Pro+", PlanCode: planCode, RerunDays: 0, UnlimitedRun: true, TargetPages: true, LostFound: true, ExportCSV: true, AutoRecrawl: true}
	case models.PlanCodeProMonthly:
		return AuditLimits{PlanLabel: "SEO", PlanCode: planCode, RerunDays: 0, UnlimitedRun: true, TargetPages: true, LostFound: true, ExportCSV: true, AutoRecrawl: true}
	default:
		return AuditLimits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, RerunDays: 7, UnlimitedRun: false, TargetPages: false, LostFound: false, ExportCSV: false, AutoRecrawl: false}
	}
}

// ForPlan returns all three Link Building limit sets for a user plan.
func ForPlan(planCode string, isAdmin bool) (AnalyticsLimits, ReferringLimits, AuditLimits) {
	return analyticsForPlan(planCode, isAdmin), referringForPlan(planCode, isAdmin), auditForPlan(planCode, isAdmin)
}

func planOrFree(code string) string {
	if code == "" {
		return models.PlanCodeFree
	}
	return code
}
