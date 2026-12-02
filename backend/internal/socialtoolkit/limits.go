// Package socialtoolkit holds Semrush Social Toolkit analog plan limits and honest reports.
package socialtoolkit

import "backend/internal/models"

// Limits maps Semrush Social Toolkit access onto DMTool plans.
// Influencer Analytics and Media Monitoring stay Not implemented even on Advanced.
//
//	free        → Free — 10 rows, 3 competitors, 10 scheduled posts/month, no CSV
//	pro_monthly → SEO — 50 rows, 10 competitors, 50 scheduled posts/month
//	pro_yearly  → Pro+ — 100 rows, 20 competitors, unlimited scheduled posts
//	admin role  → Advanced — 200 rows; Advanced tools still have no vendor feed
type Limits struct {
	PlanLabel           string `json:"plan_label"`
	PlanCode            string `json:"plan_code"`
	RequestsPerDay      int    `json:"requests_per_day"`
	ResultsPerReport    int    `json:"results_per_report"`
	ExportCSV           bool   `json:"export_csv"`
	SocialProfiles      int    `json:"social_profiles"`
	ScheduledPostsMonth int    `json:"scheduled_posts_month"` // -1 = unlimited
	CompetitorProfiles  int    `json:"competitor_profiles"`
	InfluencerAccess    bool   `json:"influencer_access"`
	MediaMonitoring     bool   `json:"media_monitoring"`
	MediaKeywords       int    `json:"media_keywords"`
}

// ForPlan returns Social Toolkit analog caps.
func ForPlan(planCode string, isAdmin bool) Limits {
	if isAdmin {
		return Limits{
			PlanLabel: "Advanced", PlanCode: planOrFree(planCode),
			RequestsPerDay: 10000, ResultsPerReport: 200, ExportCSV: true,
			SocialProfiles: 10, ScheduledPostsMonth: -1, CompetitorProfiles: 20,
			InfluencerAccess: true, MediaMonitoring: true, MediaKeywords: 10,
		}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return Limits{
			PlanLabel: "Pro+", PlanCode: planCode,
			RequestsPerDay: 5000, ResultsPerReport: 100, ExportCSV: true,
			SocialProfiles: 10, ScheduledPostsMonth: -1, CompetitorProfiles: 20,
		}
	case models.PlanCodeProMonthly:
		return Limits{
			PlanLabel: "SEO", PlanCode: planCode,
			RequestsPerDay: 3000, ResultsPerReport: 50, ExportCSV: true,
			SocialProfiles: 5, ScheduledPostsMonth: 50, CompetitorProfiles: 10,
		}
	default:
		return Limits{
			PlanLabel: "Free", PlanCode: models.PlanCodeFree,
			RequestsPerDay: 10, ResultsPerReport: 10, ExportCSV: false,
			SocialProfiles: 3, ScheduledPostsMonth: 10, CompetitorProfiles: 3,
		}
	}
}

func planOrFree(code string) string {
	if code == "" {
		return models.PlanCodeFree
	}
	return code
}
