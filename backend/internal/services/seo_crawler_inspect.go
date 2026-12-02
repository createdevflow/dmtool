package services

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

const (
	pageInspectLinkCap    = 200
	pageInspectDensityCap = 50
)

// PageLink is one <a href> on the inspected page.
type PageLink struct {
	Href     string `json:"href"`
	Text     string `json:"text,omitempty"`
	Rel      string `json:"rel,omitempty"`
	Internal bool   `json:"internal"`
	Nofollow bool   `json:"nofollow"`
}

// DensityWord is one token in on-page keyword density.
type DensityWord struct {
	Word    string  `json:"word"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

// PageInspectResult is a single-URL on-page inspect (SEOquake analog).
// It does not run PageSpeed Insights or a sitewide crawl.
type PageInspectResult struct {
	URL              string             `json:"url"`
	FinalURL         string             `json:"final_url,omitempty"`
	StatusCode       int                `json:"status_code"`
	LoadTimeMs       int64              `json:"load_time_ms"`
	Title            string             `json:"title,omitempty"`
	MetaDescription  string             `json:"meta_description,omitempty"`
	H1s              []string           `json:"h1s,omitempty"`
	OGTitle          string             `json:"og_title,omitempty"`
	OGDescription    string             `json:"og_description,omitempty"`
	OGImage          string             `json:"og_image,omitempty"`
	Viewport         string             `json:"viewport,omitempty"`
	Canonical        string             `json:"canonical,omitempty"`
	WordCount        int                `json:"word_count"`
	ImageCount       int                `json:"image_count"`
	ImagesMissingAlt int                `json:"images_missing_alt"`
	HTTPS            HTTPSReport        `json:"https"`
	Indexability     IndexabilityReport `json:"indexability"`
	Markup           MarkupReport       `json:"markup"`
	Checks           []AuditCheck       `json:"checks"`
	Links            []PageLink         `json:"links"`
	Density          []DensityWord      `json:"density"`
	FetchedAt        time.Time          `json:"fetched_at"`
	Source           string             `json:"source"`
	Error            string             `json:"error,omitempty"`
}

func (r PageInspectResult) HasAnyData() bool {
	return r.StatusCode > 0 || strings.TrimSpace(r.Title) != "" || len(r.Checks) > 0
}

func (c *seoCrawler) InspectOnPage(targetURL string) (*PageInspectResult, error) {
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}
	parsedURL, err := url.Parse(targetURL)
	if err != nil || parsedURL.Host == "" {
		return nil, fmt.Errorf("invalid URL")
	}
	parsedURL.Fragment = ""
	targetURL = parsedURL.String()

	out := &PageInspectResult{
		URL:       targetURL,
		FetchedAt: time.Now().UTC(),
		Source:    "crawler",
		H1s:       []string{},
		Checks:    []AuditCheck{},
		Links:     []PageLink{},
		Density:   []DensityWord{},
	}

	start := time.Now()
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("User-Agent", "DMTool-SEOCrawler/2.0 (+https://dmtool.app)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := c.client.Do(req)
	if err != nil {
		out.Error = err.Error()
		out.Checks = append(out.Checks, AuditCheck{
			Category: "accessibility", Label: "Page Reachability",
			Status: CheckFail, Severity: "high",
			Detail:         "Failed to fetch the page: " + err.Error(),
			Recommendation: "Ensure the URL is publicly accessible and returns a 200 OK response.",
		})
		return out, nil
	}
	defer resp.Body.Close()
	out.LoadTimeMs = time.Since(start).Milliseconds()
	out.StatusCode = resp.StatusCode
	if resp.Request != nil && resp.Request.URL != nil {
		out.FinalURL = resp.Request.URL.String()
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}
	doc, err := html.Parse(strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	out.Title = extractTitle(doc)
	out.MetaDescription = extractMetaContent(doc, "description")
	out.H1s = extractH1s(doc)
	out.OGTitle = extractMetaProperty(doc, "og:title")
	out.OGDescription = extractMetaProperty(doc, "og:description")
	out.OGImage = extractMetaProperty(doc, "og:image")
	out.Viewport = extractMetaContent(doc, "viewport")
	out.Canonical = strings.TrimSpace(extractLinkHref(doc, "canonical"))
	out.ImagesMissingAlt = countImagesMissingAlt(doc)
	out.ImageCount = countImages(doc)

	finalURL := parsedURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}

	httpsReport, httpsChecks := InspectHTTPS(c.client, finalURL, doc, resp.Header, out.FetchedAt)
	out.HTTPS = httpsReport
	out.Checks = append(out.Checks, httpsChecks...)

	idxReport, idxChecks := InspectIndexability(finalURL, doc, resp.Header, out.FetchedAt)
	out.Indexability = idxReport
	out.Checks = append(out.Checks, idxChecks...)

	markupReport, markupChecks := InspectMarkup(doc, out.FetchedAt)
	out.Markup = markupReport
	out.Checks = append(out.Checks, markupChecks...)

	if resp.StatusCode == 200 {
		out.Checks = append(out.Checks, AuditCheck{
			Category: "accessibility", Label: "HTTP Status",
			Status: CheckPass, Severity: "high",
			Detail: fmt.Sprintf("Page returned HTTP %d OK.", resp.StatusCode),
		})
	} else {
		out.Checks = append(out.Checks, AuditCheck{
			Category: "accessibility", Label: "HTTP Status",
			Status: CheckFail, Severity: "high",
			Detail:         fmt.Sprintf("Page returned HTTP %d.", resp.StatusCode),
			Recommendation: "Ensure the URL returns a 200 OK status code for search engines to index it.",
		})
	}

	visible := extractVisibleText(doc)
	tokens := tokenizeWords(visible)
	out.WordCount = len(tokens)
	out.Density = keywordDensity(tokens, pageInspectDensityCap)
	out.Links = extractPageLinks(doc, finalURL, pageInspectLinkCap)
	return out, nil
}

func countImages(n *html.Node) int {
	count := 0
	if n.Type == html.ElementNode && n.Data == "img" {
		count++
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		count += countImages(c)
	}
	return count
}

func extractVisibleText(n *html.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == html.ElementNode {
		switch n.Data {
		case "script", "style", "noscript", "svg":
			return ""
		}
	}
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t := extractVisibleText(c)
		if t == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(t)
	}
	return b.String()
}

func extractPageLinks(n *html.Node, page *url.URL, capN int) []PageLink {
	out := []PageLink{}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if capN > 0 && len(out) >= capN {
			return
		}
		if node.Type == html.ElementNode && node.Data == "a" {
			href, rel := "", ""
			for _, a := range node.Attr {
				switch a.Key {
				case "href":
					href = strings.TrimSpace(a.Val)
				case "rel":
					rel = strings.ToLower(strings.TrimSpace(a.Val))
				}
			}
			if href != "" && !strings.HasPrefix(href, "javascript:") && href != "#" {
				abs := href
				internal := false
				if page != nil {
					if u, err := page.Parse(href); err == nil {
						abs = u.String()
						internal = strings.EqualFold(u.Hostname(), page.Hostname())
					}
				}
				out = append(out, PageLink{
					Href:     abs,
					Text:     truncate(extractText(node), 80),
					Rel:      rel,
					Internal: internal,
					Nofollow: strings.Contains(rel, "nofollow"),
				})
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return out
}

var wordToken = regexp.MustCompile(`[A-Za-z][A-Za-z0-9'-]{2,}`)

var densityStop = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "this": true, "that": true,
	"from": true, "your": true, "you": true, "are": true, "was": true, "were": true,
	"been": true, "have": true, "has": true, "had": true, "not": true, "but": true,
	"they": true, "their": true, "them": true, "will": true, "can": true, "our": true,
	"all": true, "any": true, "more": true, "about": true, "into": true, "than": true,
	"then": true, "also": true, "just": true, "only": true, "over": true, "such": true,
	"when": true, "what": true, "which": true, "who": true, "how": true, "why": true,
	"its": true,
}

func tokenizeWords(text string) []string {
	raw := wordToken.FindAllString(strings.ToLower(text), -1)
	out := make([]string, 0, len(raw))
	for _, w := range raw {
		w = strings.Trim(w, "'-")
		if len(w) < 3 {
			continue
		}
		if !isLetters(w[:1]) {
			continue
		}
		out = append(out, w)
	}
	return out
}

func isLetters(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func keywordDensity(tokens []string, limit int) []DensityWord {
	counts := map[string]int{}
	kept := 0
	for _, w := range tokens {
		if densityStop[w] {
			continue
		}
		counts[w]++
		kept++
	}
	if kept == 0 {
		return []DensityWord{}
	}
	type pair struct {
		w string
		n int
	}
	pairs := make([]pair, 0, len(counts))
	for w, n := range counts {
		pairs = append(pairs, pair{w, n})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].n == pairs[j].n {
			return pairs[i].w < pairs[j].w
		}
		return pairs[i].n > pairs[j].n
	})
	if limit > 0 && len(pairs) > limit {
		pairs = pairs[:limit]
	}
	out := make([]DensityWord, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, DensityWord{
			Word:    p.w,
			Count:   p.n,
			Percent: (float64(p.n) / float64(kept)) * 100,
		})
	}
	return out
}
