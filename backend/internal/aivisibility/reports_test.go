package aivisibility

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.PlanLabel != "Free" || free.RequestsPerDay != 10 || free.ResultsPerReport != 10 || free.ExportCSV {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).RequestsPerDay != 3000 {
		t.Fatal("seo")
	}
	if ForPlan(models.PlanCodeProYearly, false).RequestsPerDay != 5000 {
		t.Fatal("pro+")
	}
	if ForPlan(models.PlanCodeFree, true).RequestsPerDay != 10000 {
		t.Fatal("advanced")
	}
}

func TestBuildPromptReportsDoesNotInventDifficulty(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	empty := BuildPromptReports(limits, services.PromptResearchResult{}, false)
	if empty.TopicDifficulty.Status != "not_implemented" || empty.Intent.Status != "not_implemented" {
		t.Fatalf("difficulty/intent %+v %+v", empty.TopicDifficulty, empty.Intent)
	}
	if empty.TopicVolume.Status != "empty" || empty.BrandsMentioned.Status != "empty" {
		t.Fatalf("empty volume/brands %+v %+v", empty.TopicVolume, empty.BrandsMentioned)
	}
	got := BuildPromptReports(limits, services.PromptResearchResult{
		VolumeOK:   true,
		Volume:     1200,
		Monthly:    []services.AIMonthlySearch{{Year: 2026, Month: 5, AISearchVolume: 1200}},
		MentionsOK: true,
		Mentions: services.LLMMetrics{
			Brands:  []services.LLMBrand{{Title: "Acme", Mentions: 4}},
			Sources: []services.LLMSourceDomain{{Domain: "rival.com", Mentions: 3}},
		},
		RelatedOK: true,
		Related:   []services.RelatedKeyword{{Keyword: "seo tools", SearchVolume: 80, KD: 12}},
	}, true)
	if got.TopicVolume.Value == nil || *got.TopicVolume.Value != 1200 {
		t.Fatalf("volume %+v", got.TopicVolume)
	}
	if got.TopicDifficulty.Status != "not_implemented" {
		t.Fatal("must not invent topic difficulty")
	}
	if got.BrandsMentioned.Value == nil || *got.BrandsMentioned.Value != 1 {
		t.Fatalf("brands %+v", got.BrandsMentioned)
	}
	if len(got.Topics) != 1 || got.Topics[0].Source != "labs" {
		t.Fatalf("topics %+v", got.Topics)
	}
}

func TestBuildBrandReportsDoesNotInventSOV(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	empty := BuildBrandReports(limits, services.AIVisibilityResult{}, false)
	if empty.ShareOfVoice.Status != "not_implemented" || empty.Sentiment.Status != "not_implemented" {
		t.Fatalf("sov/sentiment %+v %+v", empty.ShareOfVoice, empty.Sentiment)
	}
	got := BuildBrandReports(limits, services.AIVisibilityResult{
		MentionsOK:  true,
		Mentions:    services.LLMMetrics{Mentions: 26},
		CitationsOK: true,
		Citations: services.LLMMetrics{
			Mentions: 9,
			Sources:  []services.LLMSourceDomain{{Domain: "news.com", Mentions: 4, AISearchVolume: 10}},
		},
	}, true)
	if got.Mentions.Value == nil || *got.Mentions.Value != 26 {
		t.Fatalf("mentions %+v", got.Mentions)
	}
	if got.Citations.Value == nil || *got.Citations.Value != 9 {
		t.Fatalf("citations %+v", got.Citations)
	}
	if got.ShareOfVoice.Status != "not_implemented" || got.Perception.Status != "not_implemented" || got.Questions.Status != "not_implemented" {
		t.Fatal("must not invent SOV/perception/questions")
	}
	if len(got.CitedSources) != 1 || got.CitedSources[0].Domain != "news.com" {
		t.Fatalf("sources %+v", got.CitedSources)
	}
}
