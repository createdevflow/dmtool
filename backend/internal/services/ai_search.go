package services

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	aiSearchCategory = "ai_search"
	llmsTxtMaxBytes  = 256 * 1024
)

// AICrawlers are the eight bots Semrush AI Search Health lists.
var AICrawlers = []string{
	"ChatGPT-User",
	"OAI-SearchBot",
	"Googlebot",
	"Google-Extended",
	"Perplexity-User",
	"PerplexityBot",
	"Claude-User",
	"Claude-SearchBot",
}

// AICrawlerRow is one robots.txt outcome for an AI crawler.
type AICrawlerRow struct {
	Agent   string `json:"agent"`
	Allowed bool   `json:"allowed"`
	Status  string `json:"status"`
	Detail  string `json:"detail"`
}

// LLMsTxtReport is the GET /llms.txt outcome.
type LLMsTxtReport struct {
	URL        string `json:"url"`
	Available  bool   `json:"available"`
	StatusCode int    `json:"status_code,omitempty"`
	Status     string `json:"status"`
	Detail     string `json:"detail"`
}

// AISearchReport is crawl-time AI Search Health inputs. The percent is
// passed checks / (8 crawlers + llms.txt). It is not Semrush's score.
type AISearchReport struct {
	Crawlers []AICrawlerRow `json:"crawlers"`
	LLMsTxt  LLMsTxtReport  `json:"llms_txt"`
	Passed   int            `json:"passed"`
	Total    int            `json:"total"`
}

// InspectAISearch fetches robots.txt and /llms.txt and returns audit checks
// in category "ai_search". Missing robots.txt is treated as allow-all.
func InspectAISearch(client *http.Client, origin *url.URL, checkedAt time.Time) (AISearchReport, []AuditCheck) {
	if client == nil {
		client = http.DefaultClient
	}
	if checkedAt.IsZero() {
		checkedAt = time.Now().UTC()
	}
	report := AISearchReport{
		Crawlers: []AICrawlerRow{},
	}
	if origin == nil || origin.Host == "" {
		return report, nil
	}
	scheme := origin.Scheme
	if scheme == "" {
		scheme = "https"
	}
	robotsURL := fmt.Sprintf("%s://%s/robots.txt", scheme, origin.Host)
	llmsURL := fmt.Sprintf("%s://%s/llms.txt", scheme, origin.Host)

	body, robotsOK, robotsDetail := fetchPlainText(client, robotsURL)
	parsed := parsedRobots{}
	if robotsOK {
		parsed = parseRobotsTxt(body)
		if parsed.looksLikeHTML {
			robotsOK = false
			robotsDetail = "robots.txt looks like HTML, so AI crawler rules cannot be read."
		}
	}

	checks := make([]AuditCheck, 0, 9)
	for _, agent := range AICrawlers {
		row := AICrawlerRow{Agent: agent}
		if !robotsOK {
			row.Status = CheckFail
			row.Detail = robotsDetail
			row.Allowed = false
		} else {
			dis, allow := robotsRulesForAgent(parsed.groups, agent)
			blocked := pathBlockedByRobots(dis, allow, "/")
			row.Allowed = !blocked
			if blocked {
				row.Status = CheckFail
				row.Detail = fmt.Sprintf("%s is blocked from the homepage by robots.txt.", agent)
			} else {
				row.Status = CheckPass
				row.Detail = fmt.Sprintf("%s is allowed to crawl /.", agent)
			}
		}
		report.Crawlers = append(report.Crawlers, row)
		status := row.Status
		sev := "medium"
		rec := ""
		if status == CheckFail {
			sev = "high"
			rec = "Add a User-agent group for " + agent + " (or User-agent: *) that allows / if this bot should see the site."
		}
		checks = append(checks, AuditCheck{
			Category:       aiSearchCategory,
			Label:          agent + " robots",
			Status:         status,
			Severity:       sev,
			Detail:         row.Detail,
			Recommendation: rec,
		})
	}

	llms := inspectLLMsTxt(client, llmsURL, checkedAt)
	report.LLMsTxt = llms
	llmsRec := ""
	if llms.Status != CheckPass {
		llmsRec = "Publish a plain-text /llms.txt at the site root describing how AI systems may use the site."
	}
	checks = append(checks, AuditCheck{
		Category:       aiSearchCategory,
		Label:          "llms.txt",
		Status:         llms.Status,
		Severity:       "medium",
		Detail:         llms.Detail,
		Recommendation: llmsRec,
	})

	report.Total = len(checks)
	for _, ch := range checks {
		if ch.Status == CheckPass {
			report.Passed++
		}
	}
	return report, checks
}

func inspectLLMsTxt(client *http.Client, llmsURL string, checkedAt time.Time) LLMsTxtReport {
	body, ok, detail := fetchPlainText(client, llmsURL)
	out := LLMsTxtReport{URL: llmsURL, Detail: detail}
	if !ok {
		out.Status = CheckFail
		if strings.Contains(detail, "HTTP 404") {
			out.Detail = fmt.Sprintf("No llms.txt at %s (HTTP 404). Last checked %s.", llmsURL, formatRobotsChecked(checkedAt))
		}
		return out
	}
	trim := strings.TrimSpace(body)
	lower := strings.ToLower(trim)
	if strings.Contains(lower, "<html") || strings.Contains(lower, "<!doctype html") {
		out.Status = CheckFail
		out.Detail = fmt.Sprintf("%s looks like HTML, not a plain-text llms.txt. Last checked %s.", llmsURL, formatRobotsChecked(checkedAt))
		return out
	}
	out.Available = true
	out.StatusCode = http.StatusOK
	if trim == "" {
		out.Status = CheckWarning
		out.Detail = fmt.Sprintf("llms.txt at %s is empty. Last checked %s.", llmsURL, formatRobotsChecked(checkedAt))
		return out
	}
	out.Status = CheckPass
	out.Detail = fmt.Sprintf("llms.txt found at %s. Last checked %s.", llmsURL, formatRobotsChecked(checkedAt))
	return out
}

func fetchPlainText(client *http.Client, target string) (body string, ok bool, detail string) {
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return "", false, "Could not build request: " + err.Error()
	}
	req.Header.Set("User-Agent", "DMTool-SEOCrawler/2.0 (+https://dmtool.app)")
	req.Header.Set("Accept", "text/plain,*/*")
	resp, err := client.Do(req)
	if err != nil {
		return "", false, "Could not fetch " + target + ": " + err.Error()
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, llmsTxtMaxBytes+1))
	if err != nil {
		return "", false, "Could not read " + target + ": " + err.Error()
	}
	if len(raw) > llmsTxtMaxBytes {
		raw = raw[:llmsTxtMaxBytes]
	}
	if resp.StatusCode == http.StatusNotFound {
		return "", false, fmt.Sprintf("HTTP 404 at %s", target)
	}
	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Sprintf("HTTP %d at %s", resp.StatusCode, target)
	}
	return string(raw), true, ""
}
