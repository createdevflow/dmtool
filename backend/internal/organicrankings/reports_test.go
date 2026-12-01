package organicrankings

import (
	"strconv"
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInventScores(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.DomainExplorerResult{}, false)
	if got.Overview.Keywords.Status != "empty" || got.Overview.Keywords.Value != nil {
		t.Fatalf("keywords %+v", got.Overview.Keywords)
	}
	if got.Overview.BrandedTraffic.Status != "not_implemented" || got.Overview.BrandedTraffic.Value != nil {
		t.Fatalf("branded invented %+v", got.Overview.BrandedTraffic)
	}
	if got.Overview.NonBrandedTraffic.Status != "not_implemented" {
		t.Fatalf("nonbranded %+v", got.Overview.NonBrandedTraffic)
	}
	if got.Topics.Locked != true {
		t.Fatalf("free topics should be locked %+v", got.Topics)
	}
	if got.Trend.Status != "empty" || len(got.Trend.Buckets) != 0 {
		t.Fatalf("trend %+v", got.Trend)
	}
	if len(got.TopKeywords) != 0 || len(got.Competitors) != 0 {
		t.Fatalf("invented rows keywords=%d competitors=%d", len(got.TopKeywords), len(got.Competitors))
	}
}

func TestBuildReportsUsesVendorPayload(t *testing.T) {
	limits := ForPlan(models.PlanCodeProYearly, false)
	got := BuildReports(limits, services.DomainExplorerResult{
		Domain:       "example.com",
		LocationName: "United States",
		OrganicOK:    true,
		Organic: services.OrganicOverview{
			ETV: 1234.5, Count: 40, Pos1: 2, Pos2To3: 5, Pos4To10: 10,
			Pos11To20: 8, Pos21To30: 5, Pos31To40: 4, Pos41To50: 3,
			Pos51To60: 3, TrafficCost: 88.2, IsNew: 1, IsUp: 4, IsDown: 2, IsLost: 0,
		},
		CompetitorsOK: true,
		Competitors: []services.CompetitorDomain{
			{Domain: "rival.com", Intersections: 12, OrganicETV: 800, OrganicCount: 20, AvgPosition: 6.1},
		},
		KeywordsOK: true,
		Keywords: []services.RankedKeyword{
			{Keyword: "buy widgets", Volume: 2200, CPC: 1.5, KD: 44, Position: 3, Intent: "transactional", URL: "https://example.com/buy", ETV: 40},
		},
	}, true)
	if got.Overview.Traffic.Value == nil || *got.Overview.Traffic.Value != 1234.5 {
		t.Fatalf("traffic %+v", got.Overview.Traffic)
	}
	if got.Overview.TrafficCost.Value == nil || *got.Overview.TrafficCost.Value != 88.2 {
		t.Fatalf("cost %+v", got.Overview.TrafficCost)
	}
	if got.Overview.BrandedTraffic.Status != "not_implemented" {
		t.Fatalf("branded must stay not implemented")
	}
	if got.Topics.Locked {
		t.Fatalf("Pro+ topics tab should unlock, still not implemented: %+v", got.Topics)
	}
	if got.Topics.Status != "not_implemented" {
		t.Fatalf("topics %+v", got.Topics)
	}
	if len(got.Trend.Buckets) < 5 || got.Trend.Buckets[0].Count != 7 {
		t.Fatalf("trend %+v", got.Trend.Buckets)
	}
	if !got.PositionChanges.OK || got.PositionChanges.IsUp != 4 {
		t.Fatalf("changes %+v", got.PositionChanges)
	}
	if len(got.TopKeywords) != 1 || got.TopKeywords[0].Keyword != "buy widgets" {
		t.Fatalf("keywords %+v", got.TopKeywords)
	}
	if got.Device != "desktop" {
		t.Fatalf("device=%s", got.Device)
	}
}

func TestBuildReportsFreeCapsKeywordRows(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	kws := make([]services.RankedKeyword, 0, 12)
	for i := 0; i < 12; i++ {
		kws = append(kws, services.RankedKeyword{Keyword: "k" + strconv.Itoa(i), Position: i + 1, Intent: "informational"})
	}
	got := BuildReports(limits, services.DomainExplorerResult{KeywordsOK: true, Keywords: kws}, true)
	if len(got.Positions) != 10 {
		t.Fatalf("free positions=%d want 10", len(got.Positions))
	}
}

func TestBuildReportsCoarseRemainderWhenFineBucketsMissing(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.DomainExplorerResult{
		OrganicOK: true,
		Organic:   services.OrganicOverview{Count: 40, Pos1: 2, Pos2To3: 5, Pos4To10: 10},
	}, true)
	keys := map[string]int{}
	for _, b := range got.Trend.Buckets {
		keys[b.Key] = b.Count
	}
	if keys["top3"] != 7 || keys["4-10"] != 10 || keys["11+"] != 23 {
		t.Fatalf("coarse buckets %+v", got.Trend.Buckets)
	}
	if _, ok := keys["11-20"]; ok {
		t.Fatalf("must not invent 11-20 when Labs did not split: %+v", got.Trend.Buckets)
	}
}

func TestForPlanFreeTenRequests(t *testing.T) {
	if ForPlan(models.PlanCodeFree, false).RequestsPerDay != 10 || ForPlan(models.PlanCodeFree, false).ResultsPerReport != 10 {
		t.Fatal("free cap")
	}
	if ForPlan(models.PlanCodeProMonthly, false).RequestsPerDay != 3000 {
		t.Fatal("seo cap")
	}
	if ForPlan(models.PlanCodeProYearly, false).RequestsPerDay != 5000 || !ForPlan(models.PlanCodeProYearly, false).Topics {
		t.Fatal("pro+ cap")
	}
	if ForPlan(models.PlanCodeFree, true).RequestsPerDay != 10000 {
		t.Fatal("admin cap")
	}
}
