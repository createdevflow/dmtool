package contentideas

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanFreeTeaser(t *testing.T) {
	topic, tmpl, swa := ForPlan(models.PlanCodeFree, false)
	if topic.PlanLabel != "Free" || topic.SearchesLifetime != 2 || topic.ResultsPerReport != 10 || topic.ExportCSV {
		t.Fatalf("topic %+v", topic)
	}
	if tmpl.TemplatesLifetime != 1 || tmpl.KeywordsPerTemplate != 10 || tmpl.SEOIdeasPerMonth != 10 || tmpl.ExportDoc {
		t.Fatalf("template %+v", tmpl)
	}
	if swa.DocumentsLifetime != 2 || swa.SmartWriterWords != 500 || swa.SmartWriterMonthly || swa.PlagiarismImplemented {
		t.Fatalf("swa %+v", swa)
	}
}

func TestForPlanProPlusUnlimited(t *testing.T) {
	topic, tmpl, swa := ForPlan(models.PlanCodeProYearly, false)
	if !topic.Unlimited || topic.SearchesLifetime != 0 || topic.ResultsPerReport != 50 {
		t.Fatalf("topic %+v", topic)
	}
	if !tmpl.Unlimited || tmpl.SEOIdeasPerMonth != 800 {
		t.Fatalf("template %+v", tmpl)
	}
	if !swa.UnlimitedDocs || !swa.SmartWriterMonthly || swa.SmartWriterWords != 1000 {
		t.Fatalf("swa %+v", swa)
	}
}

func TestBuildTopicReportsLeftoverGroupsAndHonesty(t *testing.T) {
	v := TopicVendor{
		Seed: "seo tools",
		Magic: services.KeywordMagicResult{
			Seed:          "seo tools",
			LocationName:  "United States",
			LanguageCode:  "en",
			SuggestionsOK: true,
			RelatedOK:     true,
			Suggestions: []services.MagicKeyword{
				{Keyword: "best seo tools", SearchVolume: 880, KD: 21, Source: "suggestion"},
				{Keyword: "how to use seo tools", SearchVolume: 200, KD: 12, Source: "suggestion"},
			},
			Related: []services.MagicKeyword{
				{Keyword: "keyword research", SearchVolume: 5400, KD: 48, Source: "related"},
			},
		},
		Headlines:  []Headline{{Title: "Best SEO tools in 2026", URL: "https://example.com/a", Domain: "example.com", Position: 1}},
		CoveredKWs: []string{"best seo software"},
	}
	limits := topicForPlan(models.PlanCodeFree, false)
	out := BuildTopicReports(limits, v, true)
	if len(out.Subtopics) == 0 {
		t.Fatal("expected leftover-word groups")
	}
	if out.TopicEfficiency.Status != "not_implemented" || out.TopicEfficiency.Value != nil {
		t.Fatalf("efficiency invented %+v", out.TopicEfficiency)
	}
	if out.Facebook.Status != "not_implemented" || out.Trello.Status != "not_implemented" {
		t.Fatalf("social/trello invented fb=%+v trello=%+v", out.Facebook, out.Trello)
	}
	if len(out.Headlines) != 1 || out.Headlines[0].Title != "Best SEO tools in 2026" {
		t.Fatalf("headlines %+v", out.Headlines)
	}
	foundHow := false
	for _, q := range out.Questions {
		if q == "how to use seo tools" {
			foundHow = true
		}
	}
	if !foundHow {
		t.Fatalf("questions %+v", out.Questions)
	}
	covered := false
	for _, s := range out.Subtopics {
		if s.Key == "best" && s.Covered {
			covered = true
		}
	}
	if !covered {
		t.Fatalf("expected leftover token 'best' covered by competitor ranked kw, subtopics=%+v", out.Subtopics)
	}
}

func TestScoreDocumentOriginalityNotImplemented(t *testing.T) {
	score := ScoreDocument("SEO tools guide", "SEO tools help teams research keywords. SEO tools also track ranks.", []string{"seo tools"}, nil, nil, nil, "")
	if score.Originality.Status != "not_implemented" || score.Originality.Value != nil {
		t.Fatalf("originality invented %+v", score.Originality)
	}
	if score.WordCount == 0 {
		t.Fatal("word count empty")
	}
	if score.Overall == nil || score.SEO == nil || score.Readability == nil {
		t.Fatalf("implemented scores missing %+v", score)
	}
	if score.Tone == "" {
		t.Fatal("tone empty")
	}
}
