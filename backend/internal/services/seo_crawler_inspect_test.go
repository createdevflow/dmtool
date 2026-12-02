package services

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInspectOnPageExtractsOnPageSignals(t *testing.T) {
	htmlBody := `<!doctype html><html><head>
<title>Example Tools</title>
<meta name="description" content="Rank tracking tools">
<meta name="viewport" content="width=device-width">
<link rel="canonical" href="/home">
</head><body>
<h1>Example Tools</h1>
<p>Example tools help teams track ranks. Example tools stay honest.</p>
<img src="/a.png">
<a href="/about">About</a>
<a href="https://other.test/x" rel="nofollow">Other</a>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"WebPage"}</script>
</body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(htmlBody))
	}))
	defer srv.Close()

	crawler := NewSEOCrawlerService("").(*seoCrawler)
	out, err := crawler.InspectOnPage(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if out.StatusCode != 200 || out.Title != "Example Tools" {
		t.Fatalf("status=%d title=%q", out.StatusCode, out.Title)
	}
	if out.WordCount < 5 {
		t.Fatalf("word count %d", out.WordCount)
	}
	if len(out.Density) == 0 || out.Density[0].Word != "example" {
		t.Fatalf("density %+v", out.Density)
	}
	if len(out.Links) < 2 {
		t.Fatalf("links %+v", out.Links)
	}
	internal, nofollow := false, false
	for _, l := range out.Links {
		if l.Internal {
			internal = true
		}
		if l.Nofollow {
			nofollow = true
		}
	}
	if !internal || !nofollow {
		t.Fatalf("link flags internal=%v nofollow=%v %+v", internal, nofollow, out.Links)
	}
	if out.ImagesMissingAlt < 1 {
		t.Fatalf("missing alt %d", out.ImagesMissingAlt)
	}
	if !out.Markup.Present {
		t.Fatalf("markup %+v", out.Markup)
	}
	if strings.Contains(strings.ToLower(out.Title), "sensor") {
		t.Fatal("unexpected")
	}
}
