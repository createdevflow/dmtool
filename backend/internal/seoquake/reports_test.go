package seoquake

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanCaps(t *testing.T) {
	free := ForPlan(models.PlanCodeFree, false)
	if free.ResultsPerReport != 10 || free.ExportCSV {
		t.Fatalf("free %+v", free)
	}
	if ForPlan(models.PlanCodeProMonthly, false).ResultsPerReport != 50 {
		t.Fatal("seo rows")
	}
	if ForPlan(models.PlanCodeFree, true).ResultsPerReport != 200 {
		t.Fatal("admin rows")
	}
}

func TestBuildReportsHonesty(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	empty := BuildReports(limits, services.PageInspectResult{}, DomainPeek{}, false)
	if empty.Semrush.Authority.Status != "not_implemented" || empty.Semrush.Authority.Value != nil {
		t.Fatalf("authority %+v", empty.Semrush.Authority)
	}
	if empty.Semrush.SemrushRank.Status != "not_implemented" || empty.SERPOverlay.Status != "not_implemented" || empty.SEObar.Status != "not_implemented" {
		t.Fatal("extension-only features must stay unimplemented")
	}
	if empty.Page.Title.Status != "empty" {
		t.Fatalf("empty title %+v", empty.Page.Title)
	}

	page := services.PageInspectResult{
		URL:        "https://example.com",
		StatusCode: 200,
		Title:      "Example",
		H1s:        []string{"Hello"},
		WordCount:  40,
		Density:    []services.DensityWord{{Word: "example", Count: 4, Percent: 10}},
		Links:      []services.PageLink{{Href: "https://example.com/a", Internal: true}},
		Checks:     []services.AuditCheck{{Label: "HTTP Status", Status: "pass"}},
	}
	out := BuildReports(limits, page, DomainPeek{}, true)
	if out.Page.Title.Text != "Example" || out.Page.StatusCode.Value == nil || *out.Page.StatusCode.Value != 200 {
		t.Fatalf("page %+v", out.Page)
	}
	if out.Semrush.Authority.Status != "not_implemented" || out.Semrush.MozDA.Status != "not_implemented" {
		t.Fatal("must not fill proprietary scores")
	}
	if len(out.Density) != 1 || len(out.Links) != 1 {
		t.Fatalf("density=%d links=%d", len(out.Density), len(out.Links))
	}

	peek := DomainPeek{OrganicOK: true, Organic: services.OrganicOverview{ETV: 1200, Count: 80, TrafficCost: 400}}
	filled := BuildReports(limits, page, peek, true)
	if filled.Semrush.OrganicETV.Value == nil || *filled.Semrush.OrganicETV.Value != 1200 {
		t.Fatalf("etv %+v", filled.Semrush.OrganicETV)
	}
	if filled.Semrush.SemrushRank.Status != "not_implemented" {
		t.Fatal("must not label Labs ETV as Semrush Rank")
	}
}
