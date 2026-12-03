package contenttoolkit

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.PlanLabel != "Free" || free.RequestsPerDay != 10 || free.ExportCSV || free.LLMDraftsPerDay != 2 {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).RequestsPerDay != 50 {
		t.Fatal("seo")
	}
	if ForPlan(models.PlanCodeProYearly, false).RequestsPerDay != 100 {
		t.Fatal("pro+")
	}
	if ForPlan(models.PlanCodeFree, true).RequestsPerDay != 200 {
		t.Fatal("advanced")
	}
}

func TestTopicFinderDoesNotInventRotationOrOpportunity(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	empty := BuildTopicFinder(limits, ToolkitVendor{}, false)
	if empty.Rotation.Status != "not_implemented" || empty.KeywordCount.Status != "empty" {
		t.Fatalf("empty %+v", empty)
	}
	got := BuildTopicFinder(limits, ToolkitVendor{
		Seed:      "project management",
		RelatedOK: true,
		Related: []services.RelatedKeyword{
			{Keyword: "project management software", SearchVolume: 1000, KD: 40},
			{Keyword: "agile project management", SearchVolume: 800, KD: 30},
		},
		SERPOK: true,
		Items: []services.SERPItem{
			{Type: "organic", RankAbsolute: 1, Title: "Best agile project management tools", Domain: "example.com", URL: "https://example.com/a"},
		},
	}, true)
	if got.Rotation.Status != "not_implemented" {
		t.Fatal("rotation invented")
	}
	if len(got.Topics) == 0 {
		t.Fatal("expected leftover-word topics")
	}
	for _, c := range got.Topics {
		if c.WhyWorks.Status != "not_implemented" || c.Opportunity.Status != "not_implemented" {
			t.Fatalf("invented topic labels %+v", c)
		}
		if c.WhyWorks.Value != nil || c.Opportunity.Value != nil {
			t.Fatalf("numeric opportunity %+v", c)
		}
	}
	if got.KeywordCount.Value == nil || *got.KeywordCount.Value < 1 {
		t.Fatalf("keyword count %+v", got.KeywordCount)
	}
}

func TestBriefDoesNotInventWordCount(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildBrief(limits, ToolkitVendor{
		Seed:      "seo tools",
		RelatedOK: true,
		Related:   []services.RelatedKeyword{{Keyword: "best seo tools", SearchVolume: 80, KD: 12}},
		SERPOK:    true,
		Items:     []services.SERPItem{{Type: "organic", RankAbsolute: 1, Title: "SEO tools in 2026", Domain: "a.com", URL: "https://a.com"}},
	}, true)
	if got.WordCount.Status != "not_implemented" || got.Meta.Status != "not_implemented" {
		t.Fatalf("word/meta %+v %+v", got.WordCount, got.Meta)
	}
	if len(got.Rivals) != 1 || len(got.Outline) != 1 {
		t.Fatalf("rivals/outline %+v %+v", got.Rivals, got.Outline)
	}
}

func TestOptimizerDoesNotInventContentScore(t *testing.T) {
	got := BuildOptimizer("SEO tools", "SEO tools help writers plan content. SEO tools also track ranks.", []string{"seo tools"})
	if got.ContentScore.Status != "not_implemented" || got.ContentScore.Value != nil {
		t.Fatalf("content score %+v", got.ContentScore)
	}
	if got.WordCount.Status != "ok" || got.WordCount.Value == nil {
		t.Fatalf("word count %+v", got.WordCount)
	}
	for _, c := range got.AISEO {
		if c.Status != "not_implemented" {
			t.Fatalf("ai seo %+v", c)
		}
	}
}

func TestOptimizerEmptyDoesNotInventReadability(t *testing.T) {
	got := BuildOptimizer("", "", nil)
	if got.ContentScore.Status != "not_implemented" || got.WordCount.Status != "empty" || got.Readability.Status != "empty" {
		t.Fatalf("empty invented %+v", got)
	}
}
