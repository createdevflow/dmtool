package toppages

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestBuildReportsEmptyDoesNotInventScores(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.TopPagesResult{}, false, 0, false)
	if got.Overview.Pages.Status != "empty" || got.Overview.Pages.Value != nil {
		t.Fatalf("pages %+v", got.Overview.Pages)
	}
	if got.Overview.CitedPages.Status != "not_implemented" || got.Overview.CitedPages.Value != nil {
		t.Fatalf("cited invented %+v", got.Overview.CitedPages)
	}
	if got.MainKeyword.Status != "not_implemented" {
		t.Fatalf("main keyword %+v", got.MainKeyword)
	}
	if got.Trend.Status != "empty" || len(got.Trend.Buckets) != 0 {
		t.Fatalf("trend %+v", got.Trend)
	}
	if len(got.Pages) != 0 {
		t.Fatalf("invented rows %d", len(got.Pages))
	}
	if limits.ResultsPerReport != 10 || limits.ExportCSV {
		t.Fatalf("free limits %+v", limits)
	}
}

func TestBuildReportsUsesVendorPayload(t *testing.T) {
	limits := ForPlan(models.PlanCodeProMonthly, false)
	got := BuildReports(limits, services.TopPagesResult{
		Domain:       "example.com",
		LocationName: "United States",
		PagesOK:      true,
		TotalCount:   40,
		Pages: []services.TopPage{
			{URL: "https://example.com/buy", ETV: 1200, Keywords: 8, Pos1: 1, TrafficCost: 20},
			{URL: "https://example.com/guide", ETV: 300, Keywords: 3, Pos4To10: 2},
		},
	}, true, 3000, true)
	if got.Overview.Pages.Value == nil || *got.Overview.Pages.Value != 40 {
		t.Fatalf("pages %+v", got.Overview.Pages)
	}
	if got.Overview.Traffic.Value == nil || *got.Overview.Traffic.Value != 1500 {
		t.Fatalf("traffic %+v", got.Overview.Traffic)
	}
	if got.Overview.CitedPages.Status != "not_implemented" {
		t.Fatalf("cited must stay not implemented")
	}
	if len(got.Pages) != 2 || got.Pages[0].URL != "https://example.com/buy" {
		t.Fatalf("rows %+v", got.Pages)
	}
	if got.Pages[0].TrafficPct == nil {
		t.Fatal("expected traffic % from domain ETV")
	}
	if *got.Pages[0].TrafficPct < 39.9 || *got.Pages[0].TrafficPct > 40.1 {
		t.Fatalf("pct=%v", *got.Pages[0].TrafficPct)
	}
	if got.Pages[0].MainKeyword.Status != "not_implemented" {
		t.Fatalf("main keyword %+v", got.Pages[0].MainKeyword)
	}
	if got.Device != "desktop" {
		t.Fatalf("device=%s", got.Device)
	}
	if limits.ResultsPerReport != 50 || !limits.ExportCSV {
		t.Fatalf("seo limits %+v", limits)
	}
}

func TestBuildReportsSkipsTrafficPctWithoutDomainETV(t *testing.T) {
	limits := ForPlan(models.PlanCodeFree, false)
	got := BuildReports(limits, services.TopPagesResult{
		PagesOK: true,
		Pages:   []services.TopPage{{URL: "https://example.com/", ETV: 100, Keywords: 2}},
	}, true, 0, false)
	if got.Pages[0].TrafficPct != nil {
		t.Fatalf("must not invent traffic %% from sample: %+v", got.Pages[0].TrafficPct)
	}
}
