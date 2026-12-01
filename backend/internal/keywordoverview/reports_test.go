package keywordoverview

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInvent(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, Snapshot{}, nil, false)
	if got.Overview.Volume.Status != "empty" || got.Overview.Volume.Value != nil {
		t.Fatalf("volume %+v", got.Overview.Volume)
	}
	if got.Overview.PKD.Status != "not_implemented" || got.Overview.PKD.Value != nil {
		t.Fatalf("pkd invented %+v", got.Overview.PKD)
	}
	if got.Overview.GlobalVolume.Status != "not_implemented" {
		t.Fatalf("global %+v", got.Overview.GlobalVolume)
	}
	if got.HistoricalDate.Locked != true {
		t.Fatalf("free historical should be locked %+v", got.HistoricalDate)
	}
	if len(got.Trend) != 0 || len(got.Variations) != 0 {
		t.Fatalf("invented rows")
	}
}

func TestBuildReportsUsesVendorPayload(t *testing.T) {
	limits := ForPlan(models.PlanCodeProYearly, false)
	trend := 12
	got := BuildReports(limits, Snapshot{
		Keyword:      "buy widgets",
		Found:        true,
		LocationName: "United States",
		Metrics: services.KeywordLabsMetrics{
			SearchVolume:    2200,
			CPC:             1.5,
			KD:              44,
			Competition:     0.42,
			LabsIntent:      "commercial",
			SeResultsCount:  1850000000,
			TrendMonthly:    &trend,
			SerpFeatures:    []string{"organic", "people_also_ask"},
			MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 8, SearchVolume: 1900}, {Year: 2026, Month: 9, SearchVolume: 2100}},
		},
	}, []services.RelatedKeyword{
		{Keyword: "how to buy widgets", SearchVolume: 200, KD: 12},
		{Keyword: "best widgets", SearchVolume: 800, KD: 30},
	}, true)
	if got.Overview.Volume.Value == nil || *got.Overview.Volume.Value != 2200 {
		t.Fatalf("volume %+v", got.Overview.Volume)
	}
	if got.Overview.Intent.Text != "commercial" {
		t.Fatalf("intent %+v", got.Overview.Intent)
	}
	if got.Overview.PKD.Status != "not_implemented" {
		t.Fatalf("pkd must stay not implemented")
	}
	if got.HistoricalDate.Locked {
		t.Fatalf("Pro+ historical tab unlocks, still not implemented: %+v", got.HistoricalDate)
	}
	if len(got.Trend) != 2 || got.Trend[0].Volume != 1900 || got.Trend[1].Volume != 2100 {
		t.Fatalf("trend %+v", got.Trend)
	}
	if len(got.Questions) != 1 || got.Questions[0].Keyword != "how to buy widgets" {
		t.Fatalf("questions %+v", got.Questions)
	}
	if len(got.Variations) != 1 || got.Variations[0].Keyword != "best widgets" {
		t.Fatalf("variations %+v", got.Variations)
	}
}

func TestForPlanCaps(t *testing.T) {
	if ForPlan(models.PlanCodeFree, false).RequestsPerDay != 10 || ForPlan(models.PlanCodeFree, false).BulkMax != 10 {
		t.Fatal("free cap")
	}
	if ForPlan(models.PlanCodeProMonthly, false).RequestsPerDay != 3000 {
		t.Fatal("seo cap")
	}
	if ForPlan(models.PlanCodeProYearly, false).RequestsPerDay != 5000 || !ForPlan(models.PlanCodeProYearly, false).Historical {
		t.Fatal("pro+ cap")
	}
	if ForPlan(models.PlanCodeFree, true).RequestsPerDay != 10000 {
		t.Fatal("admin cap")
	}
}

func TestIsQuestion(t *testing.T) {
	if !isQuestion("what is seo") || isQuestion("seo tools") {
		t.Fatal("question split")
	}
}
