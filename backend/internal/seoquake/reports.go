package seoquake

import (
	"strings"

	"backend/internal/services"
)

// Cell is an honest metric cell. Empty stays —. Invented scores use not_implemented.
type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func emptyCell() Cell { return Cell{Status: "empty"} }

func numCell(ok bool, n float64) Cell {
	if !ok {
		return emptyCell()
	}
	v := n
	return Cell{Status: "ok", Value: &v}
}

func intCell(ok bool, n int) Cell { return numCell(ok, float64(n)) }

func textCell(ok bool, s string) Cell {
	if !ok || strings.TrimSpace(s) == "" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

// PageInfo is the Quick View / Page Info strip.
type PageInfo struct {
	URL              Cell `json:"url"`
	FinalURL         Cell `json:"final_url"`
	StatusCode       Cell `json:"status_code"`
	LoadTimeMs       Cell `json:"load_time_ms"`
	Title            Cell `json:"title"`
	MetaDescription  Cell `json:"meta_description"`
	H1Count          Cell `json:"h1_count"`
	WordCount        Cell `json:"word_count"`
	Viewport         Cell `json:"viewport"`
	Canonical        Cell `json:"canonical"`
	Images           Cell `json:"images"`
	ImagesMissingAlt Cell `json:"images_missing_alt"`
	OGTitle          Cell `json:"og_title"`
	HTTPS            Cell `json:"https"`
	Indexable        Cell `json:"indexable"`
}

// SemrushTab is the extension Semrush panel analog. Rank/Authority stay unimplemented.
type SemrushTab struct {
	SemrushRank  Cell `json:"semrush_rank"`
	Authority    Cell `json:"authority_score"`
	MozDA        Cell `json:"moz_da"`
	Visits       Cell `json:"monthly_visits"`
	OrganicETV   Cell `json:"organic_etv"`
	OrganicCount Cell `json:"organic_count"`
	TrafficCost  Cell `json:"traffic_cost"`
	Backlinks    Cell `json:"backlinks"`
	Referring    Cell `json:"referring_domains"`
	BacklinkRank Cell `json:"backlink_rank"`
}

// Reports is the in-app page inspector payload.
type Reports struct {
	Page         PageInfo                    `json:"page"`
	H1s          []string                    `json:"h1s"`
	Checks       []services.AuditCheck       `json:"checks"`
	Density      []services.DensityWord      `json:"density"`
	Links        []services.PageLink         `json:"links"`
	Markup       services.MarkupReport       `json:"markup"`
	HTTPS        services.HTTPSReport        `json:"https"`
	Indexability services.IndexabilityReport `json:"indexability"`
	Semrush      SemrushTab                  `json:"semrush"`
	SERPOverlay  Cell                        `json:"serp_overlay"`
	SEObar       Cell                        `json:"seobar"`
	Extension    Cell                        `json:"chrome_extension"`
	Honesty      string                      `json:"honesty"`
}

// Honesty explains what this page is.
func Honesty() string {
	return "This is an in-app URL inspector (our crawler HTML). It is not the SEOquake Chrome extension, not SEObar, and not a SERP overlay. Semrush Rank, Authority Score, Moz DA, and Traffic & Market visits stay Not implemented. Cached Domain Overview Labs ETV may appear on the Semrush tab when a snapshot exists. Empty cells stay —."
}

func emptyReports(_ Limits) Reports {
	return Reports{
		Page: PageInfo{
			URL: emptyCell(), FinalURL: emptyCell(), StatusCode: emptyCell(), LoadTimeMs: emptyCell(),
			Title: emptyCell(), MetaDescription: emptyCell(), H1Count: emptyCell(), WordCount: emptyCell(),
			Viewport: emptyCell(), Canonical: emptyCell(), Images: emptyCell(), ImagesMissingAlt: emptyCell(),
			OGTitle: emptyCell(), HTTPS: emptyCell(), Indexable: emptyCell(),
		},
		H1s:     []string{},
		Checks:  []services.AuditCheck{},
		Density: []services.DensityWord{},
		Links:   []services.PageLink{},
		Semrush: SemrushTab{
			SemrushRank:  notImplemented("Semrush Rank is a global ordinal we do not have."),
			Authority:    notImplemented("Authority Score is Semrush proprietary."),
			MozDA:        notImplemented("Moz Domain Authority is not provided."),
			Visits:       notImplemented("Monthly visits come from Traffic & Market, which we do not ship."),
			OrganicETV:   emptyCell(),
			OrganicCount: emptyCell(),
			TrafficCost:  emptyCell(),
			Backlinks:    emptyCell(),
			Referring:    emptyCell(),
			BacklinkRank: emptyCell(),
		},
		SERPOverlay: notImplemented("SERP Overlay is a Chrome extension feature, not an in-app report."),
		SEObar:      notImplemented("SEObar is a Chrome toolbar, not an in-app report."),
		Extension:   notImplemented("Install SEOquake from the Chrome Web Store. This page does not claim to be that extension."),
		Honesty:     Honesty(),
	}
}

// DomainPeek is optional cached Domain Overview / explorer data for the Semrush tab.
type DomainPeek struct {
	OrganicOK   bool
	Organic     services.OrganicOverview
	BacklinksOK bool
	Backlinks   services.BacklinkOverview
}

// BuildReports maps a crawler inspect into honest SEOquake analog cells.
func BuildReports(limits Limits, page services.PageInspectResult, peek DomainPeek, hasData bool) Reports {
	out := emptyReports(limits)
	if !hasData {
		return out
	}
	out.Page.URL = textCell(true, page.URL)
	out.Page.FinalURL = textCell(page.FinalURL != "", page.FinalURL)
	if page.StatusCode > 0 {
		out.Page.StatusCode = intCell(true, page.StatusCode)
	}
	if page.LoadTimeMs > 0 {
		out.Page.LoadTimeMs = intCell(true, int(page.LoadTimeMs))
	}
	out.Page.Title = textCell(true, page.Title)
	out.Page.MetaDescription = textCell(true, page.MetaDescription)
	out.Page.H1Count = intCell(true, len(page.H1s))
	out.Page.WordCount = intCell(true, page.WordCount)
	out.Page.Viewport = textCell(true, page.Viewport)
	out.Page.Canonical = textCell(true, page.Canonical)
	out.Page.Images = intCell(true, page.ImageCount)
	out.Page.ImagesMissingAlt = intCell(true, page.ImagesMissingAlt)
	out.Page.OGTitle = textCell(true, page.OGTitle)
	if page.HTTPS.URL != "" || page.HTTPS.ServesHTTPS {
		if page.HTTPS.ServesHTTPS {
			out.Page.HTTPS = textCell(true, "https")
		} else {
			out.Page.HTTPS = textCell(true, "http")
		}
	}
	if page.Indexability.URL != "" || page.Indexability.CheckedAt.IsZero() == false {
		if page.Indexability.Indexable {
			out.Page.Indexable = textCell(true, "indexable")
		} else {
			out.Page.Indexable = textCell(true, "noindex")
		}
	}
	out.H1s = page.H1s
	if out.H1s == nil {
		out.H1s = []string{}
	}
	out.Checks = page.Checks
	if out.Checks == nil {
		out.Checks = []services.AuditCheck{}
	}
	out.Density = capDensity(page.Density, limits.ResultsPerReport)
	out.Links = capLinks(page.Links, limits.ResultsPerReport)
	out.Markup = page.Markup
	out.HTTPS = page.HTTPS
	out.Indexability = page.Indexability

	if peek.OrganicOK {
		out.Semrush.OrganicETV = numCell(true, peek.Organic.ETV)
		out.Semrush.OrganicCount = intCell(true, peek.Organic.Count)
		out.Semrush.TrafficCost = numCell(true, peek.Organic.TrafficCost)
	}
	if peek.BacklinksOK {
		out.Semrush.Backlinks = intCell(true, peek.Backlinks.Backlinks)
		out.Semrush.Referring = intCell(true, peek.Backlinks.ReferringDomains)
		out.Semrush.BacklinkRank = intCell(true, peek.Backlinks.Rank)
	}
	return out
}

func capDensity(in []services.DensityWord, n int) []services.DensityWord {
	if in == nil {
		return []services.DensityWord{}
	}
	if n > 0 && len(in) > n {
		return in[:n]
	}
	return in
}

func capLinks(in []services.PageLink, n int) []services.PageLink {
	if in == nil {
		return []services.PageLink{}
	}
	if n > 0 && len(in) > n {
		return in[:n]
	}
	return in
}
