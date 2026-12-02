package socialtoolkit

import (
	"testing"
	"time"

	"backend/internal/models"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.PlanLabel != "Free" || free.ResultsPerReport != 10 || free.ExportCSV || free.CompetitorProfiles != 3 || free.InfluencerAccess {
		t.Fatalf("free %+v", free)
	}
	seo := ForPlan(models.PlanCodeProMonthly, false)
	if seo.PlanLabel != "SEO" || seo.ResultsPerReport != 50 || !seo.ExportCSV || seo.CompetitorProfiles != 10 {
		t.Fatalf("seo %+v", seo)
	}
	pro := ForPlan(models.PlanCodeProYearly, false)
	if pro.ResultsPerReport != 100 || pro.ScheduledPostsMonth != -1 || pro.MediaMonitoring {
		t.Fatalf("pro+ %+v", pro)
	}
	adv := ForPlan(models.PlanCodeFree, true)
	if adv.PlanLabel != "Advanced" || adv.ResultsPerReport != 200 || !adv.InfluencerAccess || adv.MediaKeywords != 10 {
		t.Fatalf("admin %+v", adv)
	}
}

func TestLiveMetricsDropsSimulated(t *testing.T) {
	in := []models.SocialMetric{
		{Platform: "instagram", Followers: 10, IsSimulated: true},
		{Platform: "instagram", Followers: 20, IsSimulated: false},
	}
	out := LiveMetrics(in)
	if len(out) != 1 || out[0].Followers != 20 {
		t.Fatalf("live %+v", out)
	}
}

func TestBuildDashboardNeverInventsAITips(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	empty := BuildDashboard(nil, nil, nil, 0, limits)
	if empty.AIPostingTips.Status != "not_implemented" || empty.AIPostingTips.Value != nil {
		t.Fatalf("ai tips %+v", empty.AIPostingTips)
	}
	if empty.Audience.Status != "empty" {
		t.Fatalf("audience want empty %+v", empty.Audience)
	}

	live := []models.SocialMetric{{
		Platform: "instagram", Followers: 100, Reach: 40, Engagement: 2.5, IsSimulated: false,
		ActiveTimes: `[{"day":"Tue","active":9}]`,
	}}
	out := BuildDashboard(live, live, []AccountRef{{Platform: "instagram", Handle: "acme", Connected: true, Source: "oauth"}}, 2, limits)
	if out.Audience.Value == nil || *out.Audience.Value != 100 {
		t.Fatalf("audience %+v", out.Audience)
	}
	if out.Impressions.Value == nil || *out.Impressions.Value != 40 {
		t.Fatalf("impressions %+v", out.Impressions)
	}
	if out.BestTime.Text != "Tue" {
		t.Fatalf("best time %+v", out.BestTime)
	}
	if out.AIPostingTips.Status != "not_implemented" {
		t.Fatal("must not invent AI tips")
	}
}

func TestBuildPosterUnsupportedStayNotImplemented(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	due := time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)
	out := BuildPoster([]models.Task{{ID: 1, Title: "Sale", Platform: "instagram", DueDate: &due}}, 1, limits)
	if out.ChromeExtension.Status != "not_implemented" || out.TikTok.Status != "not_implemented" || out.YouTube.Status != "not_implemented" {
		t.Fatalf("poster %+v", out)
	}
	if len(out.Posts) != 1 || out.Posts[0].Title != "Sale" {
		t.Fatalf("posts %+v", out.Posts)
	}
}

func TestBuildTrackerRowInstagramOnly(t *testing.T) {
	yt := BuildTrackerRow(1, "youtube", "acme", nil, false)
	if yt.Followers.Status != "not_implemented" {
		t.Fatalf("youtube %+v", yt.Followers)
	}
	snap := &TrackerSnapshot{Name: "Acme", Followers: 12, Posts: 3, Source: "instagram_public"}
	ig := BuildTrackerRow(2, "instagram", "acme", snap, true)
	if ig.Followers.Value == nil || *ig.Followers.Value != 12 || !ig.OK {
		t.Fatalf("ig %+v", ig)
	}
	if ig.Engagement.Status != "empty" {
		t.Fatalf("must not invent engagement %+v", ig.Engagement)
	}
}

func TestBuildInfluencerAndMediaNeverInvent(t *testing.T) {
	free := BuildInfluencer(ForPlan(models.PlanCodeFree, false))
	if free.FitScore.Status != "not_implemented" || free.FitScore.Value != nil {
		t.Fatalf("fit %+v", free.FitScore)
	}
	if free.Discovery.Status != "locked" {
		t.Fatalf("free discovery want locked %+v", free.Discovery)
	}
	adv := BuildInfluencer(ForPlan(models.PlanCodeFree, true))
	if adv.Discovery.Status != "not_implemented" || adv.Discovery.Value != nil {
		t.Fatalf("adv discovery %+v", adv.Discovery)
	}
	media := BuildMediaMonitoring(ForPlan(models.PlanCodeProMonthly, false))
	if media.Mentions.Status != "locked" || media.Sentiment.Status != "not_implemented" {
		t.Fatalf("media %+v", media)
	}
}

func TestBuildContentInsightsFromTopContent(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	live := []models.SocialMetric{{
		Platform: "instagram", EngagementCount: 9, IsSimulated: false,
		TopContent:   `[{"type":"Reel","interactions":4,"caption":"hi"}]`,
		ContentSplit: `[{"type":"reel","count":2}]`,
	}}
	out := BuildContentInsights(live, []models.Task{{Tags: "launch, sale"}}, limits)
	if out.Campaigns.Status != "not_implemented" {
		t.Fatal("campaigns must stay unimplemented")
	}
	if len(out.Posts) != 1 || out.Posts[0].Type != "Reel" {
		t.Fatalf("posts %+v", out.Posts)
	}
	if out.Tags.Text == "" {
		t.Fatalf("tags %+v", out.Tags)
	}
}
