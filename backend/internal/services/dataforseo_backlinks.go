package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

const backlinkAnalyticsMax = 200

// BacklinkAnalyticsResult is a multi-section DataForSEO Backlinks pull.
type BacklinkAnalyticsResult struct {
	Domain           string               `json:"domain"`
	Source           string               `json:"source"`
	LocationCode     int                  `json:"location_code"`
	LocationName     string               `json:"location_name"`
	LanguageCode     string               `json:"language_code"`
	Audit            BacklinkAudit        `json:"audit"`
	SummaryOK        bool                 `json:"summary_ok"`
	SummaryError     string               `json:"summary_error,omitempty"`
	Referring        []ReferringDomain    `json:"referring"`
	ReferringOK      bool                 `json:"referring_ok"`
	ReferringError   string               `json:"referring_error,omitempty"`
	ReferringTotal   int                  `json:"referring_total"`
	Links            []BacklinkRow        `json:"links"`
	LinksOK          bool                 `json:"links_ok"`
	LinksError       string               `json:"links_error,omitempty"`
	LinksTotal       int                  `json:"links_total"`
	Anchors          []BacklinkAnchor     `json:"anchors"`
	AnchorsOK        bool                 `json:"anchors_ok"`
	AnchorsError     string               `json:"anchors_error,omitempty"`
	Pages            []BacklinkPage       `json:"pages"`
	PagesOK          bool                 `json:"pages_ok"`
	PagesError       string               `json:"pages_error,omitempty"`
	Competitors      []BacklinkCompetitor `json:"competitors"`
	CompetitorsOK    bool                 `json:"competitors_ok"`
	CompetitorsError string               `json:"competitors_error,omitempty"`
	NewLost          []NewLostPoint       `json:"new_lost"`
	NewLostOK        bool                 `json:"new_lost_ok"`
	NewLostError     string               `json:"new_lost_error,omitempty"`
	Networks         []ReferringNetwork   `json:"networks"`
	NetworksOK       bool                 `json:"networks_ok"`
	NetworksError    string               `json:"networks_error,omitempty"`
	Compare          []BulkBacklinkRow    `json:"compare,omitempty"`
	Bulk             []BulkBacklinkRow    `json:"bulk,omitempty"`
	FetchedAt        time.Time            `json:"fetched_at"`
	Cached           bool                 `json:"cached"`
}

func (r BacklinkAnalyticsResult) HasAnyData() bool {
	return r.SummaryOK || r.ReferringOK || r.LinksOK || r.AnchorsOK || r.PagesOK ||
		r.CompetitorsOK || r.NewLostOK || r.NetworksOK || len(r.Bulk) > 0 || len(r.Compare) > 0
}

// BacklinkRow is one inbound link from /v3/backlinks/backlinks/live.
type BacklinkRow struct {
	URLFrom       string   `json:"url_from"`
	Title         string   `json:"title"`
	URLTo         string   `json:"url_to"`
	Anchor        string   `json:"anchor"`
	DomainFrom    string   `json:"domain_from"`
	Rank          int      `json:"rank"`
	ExternalLinks int      `json:"external_links"`
	InternalLinks int      `json:"internal_links"`
	FirstSeen     string   `json:"first_seen"`
	LastSeen      string   `json:"last_seen"`
	Type          string   `json:"type"`
	Dofollow      bool     `json:"dofollow"`
	Attributes    []string `json:"attributes,omitempty"`
	IsNew         bool     `json:"is_new"`
	IsLost        bool     `json:"is_lost"`
}

// BacklinkAnchor is one anchor group.
type BacklinkAnchor struct {
	Anchor           string `json:"anchor"`
	Backlinks        int    `json:"backlinks"`
	ReferringDomains int    `json:"referring_domains"`
	Rank             int    `json:"rank"`
	FirstSeen        string `json:"first_seen"`
	LastSeen         string `json:"last_seen"`
}

// BacklinkPage is a target page that attracts links.
type BacklinkPage struct {
	URL              string `json:"url"`
	Backlinks        int    `json:"backlinks"`
	ReferringDomains int    `json:"referring_domains"`
	Rank             int    `json:"rank"`
	FirstSeen        string `json:"first_seen"`
}

// BacklinkCompetitor is a similar-profile domain.
type BacklinkCompetitor struct {
	Domain        string `json:"domain"`
	Intersections int    `json:"intersections"`
	Rank          int    `json:"rank"`
	AvgBacklinks  int    `json:"avg_backlinks"`
}

// NewLostPoint is one month of new vs lost counts.
type NewLostPoint struct {
	Date                 string `json:"date"`
	NewBacklinks         int    `json:"new_backlinks"`
	LostBacklinks        int    `json:"lost_backlinks"`
	NewReferringDomains  int    `json:"new_referring_domains"`
	LostReferringDomains int    `json:"lost_referring_domains"`
}

// ReferringNetwork is a referring IP/subnet.
type ReferringNetwork struct {
	Address          string `json:"address"`
	Rank             int    `json:"rank"`
	Backlinks        int    `json:"backlinks"`
	ReferringDomains int    `json:"referring_domains"`
}

// BulkBacklinkRow is one target from bulk endpoints.
type BulkBacklinkRow struct {
	Target           string `json:"target"`
	Rank             int    `json:"rank"`
	Backlinks        int    `json:"backlinks"`
	ReferringDomains int    `json:"referring_domains"`
	SpamScore        int    `json:"spam_score"`
	NewBacklinks     int    `json:"new_backlinks"`
	LostBacklinks    int    `json:"lost_backlinks"`
	RankOK           bool   `json:"rank_ok"`
	BacklinksOK      bool   `json:"backlinks_ok"`
	ReferringOK      bool   `json:"referring_ok"`
	SpamOK           bool   `json:"spam_ok"`
}

// BacklinkAnalytics pulls summary plus list sections. Failed sections stay empty.
// Bulk-only when bulk is set. Compare uses bulk endpoints for extra hosts.
func (s *dataForSEO) BacklinkAnalytics(ctx context.Context, domain string, limit int, compare, bulk []string) (BacklinkAnalyticsResult, error) {
	out := BacklinkAnalyticsResult{
		Source:       "dataforseo",
		LocationCode: DataForSEOLocation,
		LocationName: DataForSEOLocationName,
		LanguageCode: DataForSEOLanguage,
		FetchedAt:    time.Now().UTC(),
		Referring:    []ReferringDomain{},
		Links:        []BacklinkRow{},
		Anchors:      []BacklinkAnchor{},
		Pages:        []BacklinkPage{},
		Competitors:  []BacklinkCompetitor{},
		NewLost:      []NewLostPoint{},
		Networks:     []ReferringNetwork{},
		Compare:      []BulkBacklinkRow{},
		Bulk:         []BulkBacklinkRow{},
		Audit:        BacklinkAudit{LinkTypes: map[string]int{}, LinkAttributes: map[string]int{}},
	}
	if !s.Configured() {
		return out, ErrDataForSEONotConfigured
	}
	if limit < 1 {
		limit = 10
	}
	if limit > backlinkAnalyticsMax {
		limit = backlinkAnalyticsMax
	}

	bulkHosts := uniqueHosts(bulk, backlinkAnalyticsMax)
	if len(bulkHosts) > 0 {
		out.Bulk = s.fillBulkRows(ctx, bulkHosts)
		return out, nil
	}

	host := NormalizeDomain(domain)
	if host == "" {
		return out, fmt.Errorf("invalid domain")
	}
	out.Domain = host

	var wg sync.WaitGroup
	var mu sync.Mutex
	run := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}

	run(func() {
		tmp := BacklinkExplorerResult{}
		if err := s.fillBacklinkAudit(ctx, host, &tmp); err != nil {
			mu.Lock()
			out.SummaryError = err.Error()
			mu.Unlock()
			return
		}
		mu.Lock()
		out.Audit = tmp.Audit
		out.SummaryOK = true
		mu.Unlock()
	})
	run(func() {
		rows, total, err := s.fetchReferringDomains(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.ReferringError = err.Error()
			return
		}
		out.Referring = rows
		out.ReferringTotal = total
		out.ReferringOK = true
	})
	run(func() {
		rows, total, err := s.fetchBacklinkRows(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.LinksError = err.Error()
			return
		}
		out.Links = rows
		out.LinksTotal = total
		out.LinksOK = true
	})
	run(func() {
		rows, err := s.fetchAnchors(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.AnchorsError = err.Error()
			return
		}
		out.Anchors = rows
		out.AnchorsOK = true
	})
	run(func() {
		rows, err := s.fetchDomainPages(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.PagesError = err.Error()
			return
		}
		out.Pages = rows
		out.PagesOK = true
	})
	run(func() {
		rows, err := s.fetchBacklinkCompetitors(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.CompetitorsError = err.Error()
			return
		}
		out.Competitors = rows
		out.CompetitorsOK = true
	})
	run(func() {
		rows, err := s.fetchNewLost(ctx, host)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.NewLostError = err.Error()
			return
		}
		out.NewLost = rows
		out.NewLostOK = true
	})
	run(func() {
		rows, err := s.fetchReferringNetworks(ctx, host, limit)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			out.NetworksError = err.Error()
			return
		}
		out.Networks = rows
		out.NetworksOK = true
	})
	wg.Wait()

	compareHosts := uniqueHosts(compare, 4)
	filtered := make([]string, 0, len(compareHosts))
	for _, h := range compareHosts {
		if h != host {
			filtered = append(filtered, h)
		}
	}
	if len(filtered) > 0 {
		out.Compare = s.fillBulkRows(ctx, append([]string{host}, filtered...))
	}
	return out, nil
}

func (s *dataForSEO) fetchReferringDomains(ctx context.Context, host string, limit int) ([]ReferringDomain, int, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/referring_domains/live", map[string]any{
		"target":                     host,
		"limit":                      limit,
		"order_by":                   []string{"rank,desc"},
		"include_subdomains":         true,
		"exclude_internal_backlinks": true,
		"backlinks_status_type":      "live",
	})
	if err != nil {
		return nil, 0, err
	}
	var wrap []struct {
		TotalCount int `json:"total_count"`
		Items      []struct {
			Domain                 string `json:"domain"`
			Rank                   int    `json:"rank"`
			Backlinks              int    `json:"backlinks"`
			ReferringPages         int    `json:"referring_pages"`
			BacklinksSpamScore     int    `json:"backlinks_spam_score"`
			FirstSeen              string `json:"first_seen"`
			LastSeen               string `json:"last_seen"`
			LostDate               string `json:"lost_date"`
			BrokenBacklinks        int    `json:"broken_backlinks"`
			ReferringPagesNofollow int    `json:"referring_pages_nofollow"`
			Country                string `json:"country"`
			IPAddress              string `json:"ip_address"`
			IsLost                 bool   `json:"is_lost"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, 0, err
	}
	out := []ReferringDomain{}
	total := 0
	if len(wrap) == 0 {
		return out, 0, nil
	}
	total = wrap[0].TotalCount
	for _, item := range wrap[0].Items {
		domain := strings.TrimSpace(item.Domain)
		if domain == "" {
			continue
		}
		if NormalizeDomain(domain) == host {
			continue
		}
		out = append(out, ReferringDomain{
			Domain:          domain,
			Rank:            item.Rank,
			Backlinks:       item.Backlinks,
			ReferringPages:  item.ReferringPages,
			SpamScore:       item.BacklinksSpamScore,
			FirstSeen:       strings.TrimSpace(item.FirstSeen),
			LastSeen:        strings.TrimSpace(item.LastSeen),
			BrokenBacklinks: item.BrokenBacklinks,
			NofollowPages:   item.ReferringPagesNofollow,
			Country:         strings.TrimSpace(item.Country),
			IPAddress:       strings.TrimSpace(item.IPAddress),
			IsLost:          item.IsLost || strings.TrimSpace(item.LostDate) != "",
		})
	}
	return out, total, nil
}

func (s *dataForSEO) fetchBacklinkRows(ctx context.Context, host string, limit int) ([]BacklinkRow, int, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/backlinks/live", map[string]any{
		"target":                     host,
		"limit":                      limit,
		"mode":                       "as_is",
		"include_subdomains":         true,
		"exclude_internal_backlinks": true,
		"backlinks_status_type":      "live",
	})
	if err != nil {
		return nil, 0, err
	}
	var wrap []struct {
		TotalCount int `json:"total_count"`
		Items      []struct {
			Type                  string   `json:"type"`
			DomainFrom            string   `json:"domain_from"`
			URLFrom               string   `json:"url_from"`
			URLTo                 string   `json:"url_to"`
			Title                 string   `json:"page_from_title"`
			Anchor                string   `json:"anchor"`
			PageFromRank          int      `json:"page_from_rank"`
			DomainFromRank        int      `json:"domain_from_rank"`
			PageFromExternalLinks int      `json:"page_from_external_links"`
			PageFromInternalLinks int      `json:"page_from_internal_links"`
			Dofollow              bool     `json:"dofollow"`
			FirstSeen             string   `json:"first_seen"`
			LastSeen              string   `json:"last_seen"`
			IsNew                 bool     `json:"is_new"`
			IsLost                bool     `json:"is_lost"`
			Attributes            []string `json:"attributes"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, 0, err
	}
	out := []BacklinkRow{}
	if len(wrap) == 0 {
		return out, 0, nil
	}
	for _, item := range wrap[0].Items {
		rank := item.PageFromRank
		if rank == 0 {
			rank = item.DomainFromRank
		}
		out = append(out, BacklinkRow{
			URLFrom:       strings.TrimSpace(item.URLFrom),
			Title:         strings.TrimSpace(item.Title),
			URLTo:         strings.TrimSpace(item.URLTo),
			Anchor:        strings.TrimSpace(item.Anchor),
			DomainFrom:    strings.TrimSpace(item.DomainFrom),
			Rank:          rank,
			ExternalLinks: item.PageFromExternalLinks,
			InternalLinks: item.PageFromInternalLinks,
			FirstSeen:     strings.TrimSpace(item.FirstSeen),
			LastSeen:      strings.TrimSpace(item.LastSeen),
			Type:          strings.TrimSpace(item.Type),
			Dofollow:      item.Dofollow,
			Attributes:    item.Attributes,
			IsNew:         item.IsNew,
			IsLost:        item.IsLost,
		})
	}
	return out, wrap[0].TotalCount, nil
}

func (s *dataForSEO) fetchAnchors(ctx context.Context, host string, limit int) ([]BacklinkAnchor, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/anchors/live", map[string]any{
		"target":                     host,
		"limit":                      limit,
		"order_by":                   []string{"backlinks,desc"},
		"include_subdomains":         true,
		"exclude_internal_backlinks": true,
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []struct {
			Anchor           string `json:"anchor"`
			Backlinks        int    `json:"backlinks"`
			ReferringDomains int    `json:"referring_domains"`
			Rank             int    `json:"rank"`
			FirstSeen        string `json:"first_seen"`
			LastSeen         string `json:"last_seen"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []BacklinkAnchor{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		out = append(out, BacklinkAnchor{
			Anchor:           item.Anchor,
			Backlinks:        item.Backlinks,
			ReferringDomains: item.ReferringDomains,
			Rank:             item.Rank,
			FirstSeen:        strings.TrimSpace(item.FirstSeen),
			LastSeen:         strings.TrimSpace(item.LastSeen),
		})
	}
	return out, nil
}

func (s *dataForSEO) fetchDomainPages(ctx context.Context, host string, limit int) ([]BacklinkPage, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/domain_pages/live", map[string]any{
		"target":             host,
		"limit":              limit,
		"order_by":           []string{"backlinks,desc"},
		"include_subdomains": true,
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []struct {
			Page             string `json:"page"`
			URL              string `json:"url"`
			Backlinks        int    `json:"backlinks"`
			ReferringDomains int    `json:"referring_domains"`
			Rank             int    `json:"rank"`
			FirstSeen        string `json:"first_seen"`
			PageSummary      struct {
				FirstSeen        string `json:"first_seen"`
				Rank             int    `json:"rank"`
				Backlinks        int    `json:"backlinks"`
				ReferringDomains int    `json:"referring_domains"`
			} `json:"page_summary"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []BacklinkPage{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		url := strings.TrimSpace(item.URL)
		if url == "" {
			url = strings.TrimSpace(item.Page)
		}
		if url == "" {
			continue
		}
		bl := item.Backlinks
		rd := item.ReferringDomains
		rank := item.Rank
		seen := item.FirstSeen
		if bl == 0 && item.PageSummary.Backlinks > 0 {
			bl = item.PageSummary.Backlinks
			rd = item.PageSummary.ReferringDomains
			rank = item.PageSummary.Rank
			seen = item.PageSummary.FirstSeen
		}
		out = append(out, BacklinkPage{
			URL:              url,
			Backlinks:        bl,
			ReferringDomains: rd,
			Rank:             rank,
			FirstSeen:        strings.TrimSpace(seen),
		})
	}
	return out, nil
}

func (s *dataForSEO) fetchBacklinkCompetitors(ctx context.Context, host string, limit int) ([]BacklinkCompetitor, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/competitors/live", map[string]any{
		"target": host,
		"limit":  limit,
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []struct {
			Target        string `json:"target"`
			Domain        string `json:"domain"`
			Intersections int    `json:"intersections"`
			Rank          int    `json:"rank"`
			AvgBacklinks  int    `json:"avg_backlinks"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []BacklinkCompetitor{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		d := strings.TrimSpace(item.Domain)
		if d == "" {
			d = strings.TrimSpace(item.Target)
		}
		if d == "" || NormalizeDomain(d) == host {
			continue
		}
		out = append(out, BacklinkCompetitor{
			Domain:        d,
			Intersections: item.Intersections,
			Rank:          item.Rank,
			AvgBacklinks:  item.AvgBacklinks,
		})
	}
	return out, nil
}

func (s *dataForSEO) fetchNewLost(ctx context.Context, host string) ([]NewLostPoint, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/timeseries_new_lost_summary/live", map[string]any{
		"target":      host,
		"group_range": "month",
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []struct {
			Date                 string `json:"date"`
			NewBacklinks         int    `json:"new_backlinks"`
			LostBacklinks        int    `json:"lost_backlinks"`
			NewReferringDomains  int    `json:"new_referring_domains"`
			LostReferringDomains int    `json:"lost_referring_domains"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []NewLostPoint{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		out = append(out, NewLostPoint{
			Date:                 strings.TrimSpace(item.Date),
			NewBacklinks:         item.NewBacklinks,
			LostBacklinks:        item.LostBacklinks,
			NewReferringDomains:  item.NewReferringDomains,
			LostReferringDomains: item.LostReferringDomains,
		})
	}
	return out, nil
}

func (s *dataForSEO) fetchReferringNetworks(ctx context.Context, host string, limit int) ([]ReferringNetwork, error) {
	raw, err := s.postLive(ctx, "/v3/backlinks/referring_networks/live", map[string]any{
		"target":   host,
		"limit":    limit,
		"order_by": []string{"rank,desc"},
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []struct {
			NetworkAddress   string `json:"network_address"`
			Rank             int    `json:"rank"`
			Backlinks        int    `json:"backlinks"`
			ReferringDomains int    `json:"referring_domains"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []ReferringNetwork{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		addr := strings.TrimSpace(item.NetworkAddress)
		if addr == "" {
			continue
		}
		out = append(out, ReferringNetwork{
			Address:          addr,
			Rank:             item.Rank,
			Backlinks:        item.Backlinks,
			ReferringDomains: item.ReferringDomains,
		})
	}
	return out, nil
}

func (s *dataForSEO) fillBulkRows(ctx context.Context, hosts []string) []BulkBacklinkRow {
	byHost := map[string]*BulkBacklinkRow{}
	for _, h := range hosts {
		byHost[h] = &BulkBacklinkRow{Target: h}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	set := func(fn func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}
	set(func() {
		raw, err := s.postLive(ctx, "/v3/backlinks/bulk_ranks/live", map[string]any{"targets": hosts})
		if err != nil {
			return
		}
		var wrap []struct {
			Items []struct {
				Target string `json:"target"`
				Rank   int    `json:"rank"`
			} `json:"items"`
		}
		if json.Unmarshal(raw, &wrap) != nil || len(wrap) == 0 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, item := range wrap[0].Items {
			h := NormalizeDomain(item.Target)
			if row, ok := byHost[h]; ok {
				row.Rank = item.Rank
				row.RankOK = true
			}
		}
	})
	set(func() {
		raw, err := s.postLive(ctx, "/v3/backlinks/bulk_backlinks/live", map[string]any{"targets": hosts})
		if err != nil {
			return
		}
		var wrap []struct {
			Items []struct {
				Target    string `json:"target"`
				Backlinks int    `json:"backlinks"`
			} `json:"items"`
		}
		if json.Unmarshal(raw, &wrap) != nil || len(wrap) == 0 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, item := range wrap[0].Items {
			h := NormalizeDomain(item.Target)
			if row, ok := byHost[h]; ok {
				row.Backlinks = item.Backlinks
				row.BacklinksOK = true
			}
		}
	})
	set(func() {
		raw, err := s.postLive(ctx, "/v3/backlinks/bulk_referring_domains/live", map[string]any{"targets": hosts})
		if err != nil {
			return
		}
		var wrap []struct {
			Items []struct {
				Target           string `json:"target"`
				ReferringDomains int    `json:"referring_domains"`
			} `json:"items"`
		}
		if json.Unmarshal(raw, &wrap) != nil || len(wrap) == 0 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, item := range wrap[0].Items {
			h := NormalizeDomain(item.Target)
			if row, ok := byHost[h]; ok {
				row.ReferringDomains = item.ReferringDomains
				row.ReferringOK = true
			}
		}
	})
	set(func() {
		raw, err := s.postLive(ctx, "/v3/backlinks/bulk_spam_score/live", map[string]any{"targets": hosts})
		if err != nil {
			return
		}
		var wrap []struct {
			Items []struct {
				Target    string `json:"target"`
				SpamScore int    `json:"spam_score"`
			} `json:"items"`
		}
		if json.Unmarshal(raw, &wrap) != nil || len(wrap) == 0 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, item := range wrap[0].Items {
			h := NormalizeDomain(item.Target)
			if row, ok := byHost[h]; ok {
				row.SpamScore = item.SpamScore
				row.SpamOK = true
			}
		}
	})
	wg.Wait()
	out := make([]BulkBacklinkRow, 0, len(hosts))
	for _, h := range hosts {
		if row := byHost[h]; row != nil {
			out = append(out, *row)
		}
	}
	return out
}

func uniqueHosts(in []string, max int) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, raw := range in {
		h := NormalizeDomain(raw)
		if h == "" || seen[h] {
			continue
		}
		seen[h] = true
		out = append(out, h)
		if max > 0 && len(out) >= max {
			break
		}
	}
	return out
}
