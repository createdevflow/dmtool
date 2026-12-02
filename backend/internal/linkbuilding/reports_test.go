package linkbuilding

import (
	"testing"

	"backend/internal/models"
	"backend/internal/services"
)

func TestForPlanFreeTeaser(t *testing.T) {
	a, r, u := ForPlan(models.PlanCodeFree, false)
	if a.PlanLabel != "Free" || a.RequestsPerDay != 10 || a.ResultsPerReport != 10 || a.ExportCSV || a.NetworkGraphFull {
		t.Fatalf("analytics %+v", a)
	}
	if r.ResultsPerReport != 10 || r.ExportCSV {
		t.Fatalf("referring %+v", r)
	}
	if u.UnlimitedRun || u.TargetPages || u.LostFound || u.RerunDays != 7 {
		t.Fatalf("audit %+v", u)
	}
}

func TestForPlanPaidCaps(t *testing.T) {
	a, _, u := ForPlan(models.PlanCodeProMonthly, false)
	if a.RequestsPerDay != 3000 || a.ResultsPerReport != 50 || !a.ExportCSV {
		t.Fatalf("seo %+v", a)
	}
	if !u.UnlimitedRun || !u.TargetPages {
		t.Fatalf("seo audit %+v", u)
	}
	a, _, u = ForPlan(models.PlanCodeProYearly, false)
	if a.RequestsPerDay != 5000 || a.ResultsPerReport != 100 || !a.NetworkGraphFull {
		t.Fatalf("pro+ %+v", a)
	}
	a, _, u = ForPlan(models.PlanCodeFree, true)
	if a.PlanLabel != "Advanced" || a.RequestsPerDay != 10000 || a.ResultsPerReport != 200 {
		t.Fatalf("admin %+v", a)
	}
	if !u.UnlimitedRun {
		t.Fatalf("admin audit %+v", u)
	}
}

func TestBuildAnalyticsReportsHonesty(t *testing.T) {
	limits := analyticsForPlan(models.PlanCodeFree, false)
	empty := BuildAnalyticsReports(limits, services.BacklinkAnalyticsResult{}, false)
	if empty.Authority.Status != "not_implemented" || empty.Authority.Value != nil {
		t.Fatalf("authority invented %+v", empty.Authority)
	}
	if empty.Toxicity.Status != "not_implemented" || empty.Visits.Status != "not_implemented" || empty.MozDA.Status != "not_implemented" {
		t.Fatalf("invented cells tox=%+v visits=%+v da=%+v", empty.Toxicity, empty.Visits, empty.MozDA)
	}
	if empty.Overview.Backlinks.Status != "empty" {
		t.Fatalf("empty overview %+v", empty.Overview.Backlinks)
	}

	v := services.BacklinkAnalyticsResult{
		SummaryOK: true,
		Audit: services.BacklinkAudit{
			Backlinks: 99, ReferringDomains: 12, Rank: 371, SpamScore: 8,
			LinkTypes: map[string]int{"anchor": 80},
		},
		ReferringOK: true,
		Referring:   []services.ReferringDomain{{Domain: "news.site", Rank: 120, Backlinks: 44}},
	}
	out := BuildAnalyticsReports(limits, v, true)
	if out.Overview.Backlinks.Status != "ok" || out.Overview.Backlinks.Value == nil || *out.Overview.Backlinks.Value != 99 {
		t.Fatalf("backlinks cell %+v", out.Overview.Backlinks)
	}
	if out.Overview.Rank.Value == nil || *out.Overview.Rank.Value != 371 {
		t.Fatalf("rank cell %+v", out.Overview.Rank)
	}
	if out.Authority.Status != "not_implemented" || out.Toxicity.Status != "not_implemented" {
		t.Fatal("must not fill Semrush proprietary scores")
	}
	if len(out.Referring) != 1 || out.Referring[0].Domain != "news.site" {
		t.Fatalf("referring %+v", out.Referring)
	}
}

func TestBuildAuditReportsLocksPaid(t *testing.T) {
	free := auditForPlan(models.PlanCodeFree, false)
	out := BuildAuditReports(free, services.BacklinkAnalyticsResult{
		SummaryOK: true, PagesOK: true, NewLostOK: true,
		Audit:   services.BacklinkAudit{Backlinks: 3},
		Pages:   []services.BacklinkPage{{URL: "https://ex.com/a"}},
		NewLost: []services.NewLostPoint{{Date: "2026-01"}},
	}, nil, nil, true)
	if out.TargetPages.Status != "locked" || out.LostFound.Status != "locked" {
		t.Fatalf("free locks %+v %+v", out.TargetPages, out.LostFound)
	}
	if len(out.IndexedPages) != 0 || len(out.NewLost) != 0 {
		t.Fatalf("free must hide paid lists pages=%d lost=%d", len(out.IndexedPages), len(out.NewLost))
	}
	if out.Toxicity.Status != "not_implemented" || out.Email.Status != "not_implemented" {
		t.Fatal("must not invent toxicity or email")
	}

	paid := auditForPlan(models.PlanCodeProYearly, false)
	paidOut := BuildAuditReports(paid, services.BacklinkAnalyticsResult{
		SummaryOK: true, PagesOK: true, NewLostOK: true,
		Pages:   []services.BacklinkPage{{URL: "https://ex.com/a"}},
		NewLost: []services.NewLostPoint{{Date: "2026-01"}},
	}, nil, nil, true)
	if paidOut.TargetPages.Status == "locked" || len(paidOut.IndexedPages) != 1 || len(paidOut.NewLost) != 1 {
		t.Fatalf("paid should show lists %+v pages=%d", paidOut.TargetPages, len(paidOut.IndexedPages))
	}
}
