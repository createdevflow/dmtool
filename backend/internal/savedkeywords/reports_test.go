package savedkeywords

import (
	"testing"
	"time"

	"backend/internal/keywordoverview"
	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInvent(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, nil)
	if len(got.Rows) != 0 || got.TotalVolume != 0 || got.KeywordCount != 0 {
		t.Fatalf("invented %+v", got)
	}
	if got.GenerateContent.Status != "not_implemented" || got.TopCompetitors.Status != "not_implemented" {
		t.Fatalf("locked %+v %+v", got.GenerateContent, got.TopCompetitors)
	}
	if limits.RefreshesPerMonth != 0 || limits.ExportCSV {
		t.Fatalf("free %+v", limits)
	}
}

func TestBuildReportsUsesStoredLabsRows(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	item := ItemFromSnapshot(1, 1, keywordoverview.Snapshot{
		Keyword: "seo tools",
		Found:   true,
		Metrics: services.KeywordLabsMetrics{
			SearchVolume:    12000,
			KD:              55,
			CPC:             1.2,
			LabsIntent:      "commercial",
			MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 9, SearchVolume: 12000}},
		},
		FetchedAt: now,
	}, []string{"blog"})
	empty := models.SavedKeywordItem{ListID: 1, UserID: 1, Keyword: "missing term", Found: false}
	got := BuildReports(limits, []models.SavedKeywordItem{item, empty})
	if got.KeywordCount != 2 || got.TotalVolume != 12000 {
		t.Fatalf("count=%d volume=%d", got.KeywordCount, got.TotalVolume)
	}
	if len(got.VolumeChart) != 1 || got.VolumeChart[0].Keyword != "seo tools" {
		t.Fatalf("chart %+v", got.VolumeChart)
	}
	if got.Rows[0].Tags[0] != "blog" || got.Rows[0].Updated != "2026-12-01" {
		t.Fatalf("row %+v", got.Rows[0])
	}
	if got.Rows[1].Found || got.Rows[1].Volume != 0 {
		t.Fatalf("empty row invented %+v", got.Rows[1])
	}
}

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.AddsPerDay != 10 || free.RefreshesPerMonth != 0 || free.ExportCSV || free.KeywordsPerAdd != 10 {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).RefreshesPerMonth != 250 {
		t.Fatal("seo")
	}
	if ForPlan(models.PlanCodeProYearly, false).RefreshesPerMonth != 1000 {
		t.Fatal("pro+")
	}
	if ForPlan(models.PlanCodeFree, true).RefreshesPerMonth != 5000 {
		t.Fatal("admin")
	}
}

func TestParseKeywordLines(t *testing.T) {
	got := ParseKeywordLines("SEO Tools, blog\nkeyword research\nseo tools", 5)
	if len(got) != 2 || got[0].Keyword != "seo tools" || got[0].Tags[0] != "blog" || got[1].Keyword != "keyword research" {
		t.Fatalf("%+v", got)
	}
	if len(ParseKeywordLines("a\nb\nc\nd\ne\nf", 5)) != 5 {
		t.Fatal("max")
	}
}
