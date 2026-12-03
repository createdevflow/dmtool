package services

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestInspectAISearchAllowsStarAndFindsLLMsTxt(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			_, _ = w.Write([]byte("User-agent: *\nAllow: /\nSitemap: https://example.com/sitemap.xml\n"))
		case "/llms.txt":
			_, _ = w.Write([]byte("# Acme\n> Site summary for AI crawlers.\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	report, checks := InspectAISearch(srv.Client(), u, time.Now().UTC())
	if len(report.Crawlers) != 8 || len(checks) != 9 {
		t.Fatalf("crawlers=%d checks=%d", len(report.Crawlers), len(checks))
	}
	if report.Passed != 9 || report.Total != 9 {
		t.Fatalf("passed=%d total=%d", report.Passed, report.Total)
	}
	if !report.LLMsTxt.Available || report.LLMsTxt.Status != CheckPass {
		t.Fatalf("llms %+v", report.LLMsTxt)
	}
	for _, row := range report.Crawlers {
		if !row.Allowed || row.Status != CheckPass {
			t.Fatalf("crawler %+v", row)
		}
	}
}

func TestInspectAISearchBlocksSpecificBotAndMissingLLMs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			_, _ = w.Write([]byte("User-agent: GPTBot\nDisallow: /\n\nUser-agent: ChatGPT-User\nDisallow: /\n\nUser-agent: *\nAllow: /\n"))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	report, checks := InspectAISearch(srv.Client(), u, time.Now().UTC())
	if report.Total != 9 {
		t.Fatalf("total=%d", report.Total)
	}
	var chatgpt AICrawlerRow
	for _, row := range report.Crawlers {
		if row.Agent == "ChatGPT-User" {
			chatgpt = row
		}
		if row.Agent == "Googlebot" && (!row.Allowed || row.Status != CheckPass) {
			t.Fatalf("googlebot should follow * allow %+v", row)
		}
	}
	if chatgpt.Allowed || chatgpt.Status != CheckFail {
		t.Fatalf("chatgpt should be blocked %+v", chatgpt)
	}
	if report.LLMsTxt.Status != CheckFail || !strings.Contains(report.LLMsTxt.Detail, "404") {
		t.Fatalf("llms %+v", report.LLMsTxt)
	}
	if report.Passed != 7 {
		t.Fatalf("passed=%d want 7 (7 of 8 crawlers + missing llms)", report.Passed)
	}
	ai := 0
	for _, ch := range checks {
		if ch.Category != aiSearchCategory {
			t.Fatalf("category %s", ch.Category)
		}
		ai++
	}
	if ai != 9 {
		t.Fatalf("ai checks=%d", ai)
	}
}

func TestRobotsRulesForAgentPrefersSpecificGroup(t *testing.T) {
	parsed := parseRobotsTxt("User-agent: *\nDisallow: /\n\nUser-agent: Google-Extended\nAllow: /\n")
	dis, allow := robotsRulesForAgent(parsed.groups, "Google-Extended")
	if pathBlockedByRobots(dis, allow, "/") {
		t.Fatal("Google-Extended should be allowed")
	}
	dis, allow = robotsRulesForAgent(parsed.groups, "PerplexityBot")
	if !pathBlockedByRobots(dis, allow, "/") {
		t.Fatal("PerplexityBot should inherit Disallow: /")
	}
}
