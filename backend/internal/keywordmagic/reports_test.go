package keywordmagic

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInvent(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.KeywordMagicResult{}, false)
	if len(got.Rows) != 0 || got.TotalVolume != 0 || got.AverageKD != nil {
		t.Fatalf("invented %+v", got)
	}
	if got.PKD.Status != "not_implemented" || got.RelatedPercent.Status != "not_implemented" {
		t.Fatalf("personalized %+v %+v", got.PKD, got.RelatedPercent)
	}
	if limits.ExportCSV {
		t.Fatal("free export must be off")
	}
}

func TestBuildReportsUsesVendorRowsAndGroups(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	got := BuildReports(limits, services.KeywordMagicResult{
		Seed:         "seo tools",
		LocationName: "United States",
		Suggestions: []services.MagicKeyword{
			{Keyword: "seo tools", SearchVolume: 12000, KD: 55, LabsIntent: "commercial", Source: "suggestion", MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 9, SearchVolume: 12000}}},
			{Keyword: "best seo tools", SearchVolume: 880, KD: 21, CPC: 1.1, LabsIntent: "commercial", Source: "suggestion"},
			{Keyword: "how to use seo tools", SearchVolume: 200, KD: 12, LabsIntent: "informational", Source: "suggestion"},
		},
		Related: []services.MagicKeyword{
			{Keyword: "keyword research", SearchVolume: 5400, KD: 48, LabsIntent: "informational", Source: "related"},
		},
		SuggestionsOK: true,
		RelatedOK:     true,
	}, true)
	if len(got.Rows) != 4 {
		t.Fatalf("rows=%d", len(got.Rows))
	}
	if got.TotalVolume != 12000+880+200+5400 {
		t.Fatalf("volume=%d", got.TotalVolume)
	}
	if got.PKD.Status != "not_implemented" {
		t.Fatal("pkd")
	}
	var best, how, related Row
	for _, r := range got.Rows {
		switch r.Keyword {
		case "best seo tools":
			best = r
		case "how to use seo tools":
			how = r
		case "keyword research":
			related = r
		}
	}
	if !best.Broad || !best.Phrase || !best.Exact || best.Group != "best" {
		t.Fatalf("best=%+v", best)
	}
	if !how.Question || how.Group != "how" {
		t.Fatalf("how=%+v", how)
	}
	if !related.Related || related.Broad {
		t.Fatalf("related=%+v", related)
	}
	if len(got.SeedTrend) != 1 || got.SeedTrend[0].Volume != 12000 {
		t.Fatalf("seed trend %+v", got.SeedTrend)
	}
}

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.RequestsPerDay != 10 || free.ResultsPerReport != 10 || free.ExportCSV || free.SeedsPerHour != 10 {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).RequestsPerDay != 3000 {
		t.Fatal("seo")
	}
	if ForPlan(models.PlanCodeFree, true).RequestsPerDay != 10000 {
		t.Fatal("admin")
	}
}

func TestMatchHelpers(t *testing.T) {
	if !containsContiguousPhrase("best seo tools", "seo tools") || containsContiguousPhrase("seo keyword tools", "seo tools") {
		t.Fatal("exact")
	}
	if !containsAllWords("tools seo best", "seo tools") {
		t.Fatal("phrase")
	}
	if !isQuestion("what is seo") || isQuestion("seo tools") {
		t.Fatal("question")
	}
}
