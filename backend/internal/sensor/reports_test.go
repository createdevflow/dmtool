package sensor

import (
	"testing"

	"backend/internal/models"
	"backend/internal/positiontracking"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.PlanLabel != "Free" || free.ResultsPerReport != 10 || free.ExportCSV {
		t.Fatalf("free %+v", free)
	}
	seo := ForPlan(models.PlanCodeProMonthly, false)
	if seo.PlanLabel != "SEO" || seo.ResultsPerReport != 50 || !seo.ExportCSV {
		t.Fatalf("seo %+v", seo)
	}
	pro := ForPlan(models.PlanCodeProYearly, false)
	if pro.ResultsPerReport != 100 {
		t.Fatalf("pro+ %+v", pro)
	}
	adv := ForPlan(models.PlanCodeFree, true)
	if adv.PlanLabel != "Advanced" || adv.ResultsPerReport != 200 {
		t.Fatalf("admin %+v", adv)
	}
}

func TestBuildReportsNeverInventsSensorScore(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	empty := BuildReports(limits, positiontracking.Snapshot{}, false)
	if empty.MarketScore.Status != "not_implemented" || empty.MarketScore.Value != nil {
		t.Fatalf("market %+v", empty.MarketScore)
	}
	if empty.Personal.Score.Status != "not_implemented" || empty.Personal.Score.Value != nil {
		t.Fatalf("personal score %+v", empty.Personal.Score)
	}
	if empty.Deviations.Status != "not_implemented" || empty.WinnersLosers.Status != "not_implemented" {
		t.Fatal("deviations/winners must stay unimplemented")
	}

	snap := positiontracking.Snapshot{
		Source: "dataforseo_serp",
		Keywords: []positiontracking.KeywordRow{
			{Keyword: "seo tools", Position: 4, OK: true, SERPFeatures: []string{"featured_snippet"}},
			{Keyword: "rank tracker", Position: 12, OK: true},
			{Keyword: "missing", Position: 0, OK: false},
		},
	}
	out := BuildReports(limits, snap, true)
	if out.MarketScore.Status != "not_implemented" || out.Personal.Score.Value != nil {
		t.Fatal("must not invent 0–10 Sensor")
	}
	if out.Personal.Tracked.Value == nil || *out.Personal.Tracked.Value != 3 {
		t.Fatalf("tracked %+v", out.Personal.Tracked)
	}
	if out.Personal.Ranked.Value == nil || *out.Personal.Ranked.Value != 2 {
		t.Fatalf("ranked %+v", out.Personal.Ranked)
	}
	if out.Personal.AvgPosition.Value == nil || *out.Personal.AvgPosition.Value != 8 {
		t.Fatalf("avg %+v", out.Personal.AvgPosition)
	}
	if len(out.Personal.Keywords) != 3 {
		t.Fatalf("keywords %d", len(out.Personal.Keywords))
	}
	if out.Personal.Keywords[0].Change.Status != "empty" {
		t.Fatalf("change must stay empty without history %+v", out.Personal.Keywords[0].Change)
	}
}
