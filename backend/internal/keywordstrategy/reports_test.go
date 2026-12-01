package keywordstrategy

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInvent(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.KeywordMagicResult{}, false)
	if len(got.Topics) != 0 || len(got.Pages) != 0 || got.TotalVolume != 0 {
		t.Fatalf("invented %+v", got)
	}
	if got.GenerateContent.Status != "not_implemented" || got.Share.Status != "not_implemented" {
		t.Fatalf("locked %+v %+v", got.GenerateContent, got.Share)
	}
	if limits.ActionsPerMonth != 0 || limits.ExportCSV {
		t.Fatalf("free %+v", limits)
	}
}

func TestBuildReportsMapsGroupsToPillars(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	got := BuildReports(limits, services.KeywordMagicResult{
		Seed:         "seo tools",
		LocationName: "United States",
		Suggestions: []services.MagicKeyword{
			{Keyword: "seo tools", SearchVolume: 12000, KD: 55, LabsIntent: "commercial", Source: "suggestion", MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 9, SearchVolume: 12000}}},
			{Keyword: "best seo tools", SearchVolume: 880, KD: 21, LabsIntent: "commercial", Source: "suggestion"},
			{Keyword: "how to use seo tools", SearchVolume: 200, KD: 12, LabsIntent: "informational", Source: "suggestion"},
		},
		Related: []services.MagicKeyword{
			{Keyword: "keyword research", SearchVolume: 5400, KD: 48, LabsIntent: "informational", Source: "related"},
		},
		SuggestionsOK: true,
		RelatedOK:     true,
	}, true)
	if len(got.Topics) == 0 || len(got.Pages) == 0 || len(got.Rows) != 4 {
		t.Fatalf("topics=%d pages=%d rows=%d", len(got.Topics), len(got.Pages), len(got.Rows))
	}
	if got.TotalVolume != 12000+880+200+5400 {
		t.Fatalf("volume=%d", got.TotalVolume)
	}
	if got.GenerateContent.Status != "not_implemented" || got.SerpCompetitors.Status != "not_implemented" {
		t.Fatal("personalized")
	}
	foundPillar := false
	for _, p := range got.Pages {
		if p.Kind == "pillar" && p.Title == "seo tools" {
			foundPillar = true
		}
	}
	if !foundPillar {
		t.Fatalf("pages %+v", got.Pages)
	}
	if len(got.SeedTrend) != 1 || got.SeedTrend[0].Volume != 12000 {
		t.Fatalf("seed trend %+v", got.SeedTrend)
	}
}

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.ActionsPerMonth != 0 || free.RefreshesPerMonth != 0 || free.ExportCSV {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).ActionsPerMonth != 10 {
		t.Fatal("seo")
	}
	if ForPlan(models.PlanCodeProYearly, false).ActionsPerMonth != 30 {
		t.Fatal("pro+")
	}
	if ForPlan(models.PlanCodeFree, true).ActionsPerMonth != 50 {
		t.Fatal("admin")
	}
}

func TestParseSeeds(t *testing.T) {
	got := ParseSeeds("SEO Tools, keyword research\ncontent strategy", 5)
	if len(got) != 3 || got[0] != "seo tools" || got[2] != "content strategy" {
		t.Fatalf("%v", got)
	}
	if len(ParseSeeds("a,b,c,d,e,f", 5)) != 5 {
		t.Fatal("max")
	}
}
