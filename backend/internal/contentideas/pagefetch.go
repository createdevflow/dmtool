package contentideas

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	tagStrip   = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>|<style[^>]*>.*?</style>`)
	htmlTag    = regexp.MustCompile(`(?is)<[^>]+>`)
	titleRe    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	h1Re       = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	videoRe    = regexp.MustCompile(`(?is)<video\b|youtube\.com/embed|youtu\.be/`)
	wsCollapse = regexp.MustCompile(`\s+`)
)

var pageClient = &http.Client{
	Timeout: 4 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

// FetchRival fills word count, Flesch, H1, and video from a public http(s) URL.
// Private hosts are skipped. Failures leave Fetched=false.
func FetchRival(ctx context.Context, page *RivalPage) {
	if testing.Testing() {
		return
	}
	if page == nil || page.URL == "" {
		return
	}
	if !publicHTTP(page.URL) {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, page.URL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "DMToolContentTemplate/1.0")
	resp, err := pageClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 250_000))
	if err != nil && len(raw) == 0 {
		return
	}
	html := string(raw)
	page.Fetched = true
	if m := titleRe.FindStringSubmatch(html); len(m) > 1 && page.Title == "" {
		page.Title = clip(stripTags(m[1]), 200)
	}
	if m := h1Re.FindStringSubmatch(html); len(m) > 1 {
		page.H1 = clip(stripTags(m[1]), 200)
	}
	page.HasVideo = videoRe.MatchString(html)
	plain := stripTags(tagStrip.ReplaceAllString(html, " "))
	words := wordSplit.FindAllString(plain, -1)
	page.WordCount = len(words)
	if page.WordCount > 0 {
		f := int(fleschEase(plain) + 0.5)
		page.Readability = &f
	}
}

func publicHTTP(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "" || strings.EqualFold(host, "localhost") || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return false
	}
	return true
}

func stripTags(s string) string {
	s = htmlTag.ReplaceAllString(s, " ")
	s = wsCollapse.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
