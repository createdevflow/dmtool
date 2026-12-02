package domainrank

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.ResultsPerReport != 10 || free.BulkTargets != 10 || free.ExportCSV {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProYearly, false).ResultsPerReport != 100 {
		t.Fatal("pro+ rows")
	}
	if ForPlan(models.PlanCodeFree, true).BulkTargets != 200 {
		t.Fatal("admin bulk")
	}
}

func TestBuildReportsNeverInventsSemrushRank(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	empty := BuildReports(limits, Snapshot{}, nil, false)
	if empty.SemrushRank.Status != "not_implemented" || empty.SemrushRank.Value != nil {
		t.Fatalf("semrush rank %+v", empty.SemrushRank)
	}
	if empty.GlobalLeaderboard.Status != "not_implemented" || empty.History.Status != "not_implemented" {
		t.Fatal("leaderboard/history must stay unimplemented")
	}

	primary := Snapshot{
		Domain:    "example.com",
		OrganicOK: true,
		Organic:   services.OrganicOverview{ETV: 500, Count: 40, PaidETV: 20, PaidCount: 2, TrafficCost: 100, IsUp: 3},
		Competitors: []services.CompetitorDomain{
			{Domain: "rival.com", OrganicETV: 800, OrganicCount: 90},
		},
	}
	list := []Snapshot{
		primary,
		{Domain: "rival.com", OrganicOK: true, Organic: services.OrganicOverview{ETV: 800, Count: 90}},
		{Domain: "small.com", OrganicOK: true, Organic: services.OrganicOverview{ETV: 10, Count: 2}},
	}
	out := BuildReports(limits, primary, list, true)
	if out.SemrushRank.Status != "not_implemented" || out.Authority.Status != "not_implemented" {
		t.Fatal("must not invent Semrush Rank or Authority Score")
	}
	if out.Overview.OrganicETV.Value == nil || *out.Overview.OrganicETV.Value != 500 {
		t.Fatalf("etv %+v", out.Overview.OrganicETV)
	}
	if len(out.Rows) != 3 || out.Rows[0].Domain != "rival.com" || out.Rows[0].ListRank != 1 {
		t.Fatalf("list rank %+v", out.Rows)
	}
	if out.Rows[1].Domain != "example.com" || out.Rows[1].ListRank != 2 {
		t.Fatalf("second %+v", out.Rows[1])
	}
	if len(out.Competitors) < 2 || out.Competitors[0].Domain != "rival.com" {
		t.Fatalf("competitors %+v", out.Competitors)
	}
}
