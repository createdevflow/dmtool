package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"backend/internal/domainrank"
	"backend/internal/models"
	"backend/internal/positiontracking"
	"backend/internal/sensor"
	"backend/internal/seoquake"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const domainRankLiveFetchCap = 8

func (h *SEOHandler) extrasPlanCode(userID uint) string {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return plan
}

// Sensor is the Semrush Sensor analog. Market 0–10 is never invented.
// Personal figures come from the project's Position Tracking snapshot.
func (h *SEOHandler) Sensor(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	project, err := h.projectRepo.FindByIDAndUser(uint(projectID), userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}

	limits := sensor.ForPlan(h.extrasPlanCode(userID), ptIsAdmin(c))
	snap := positiontracking.Snapshot{Keywords: []positiontracking.KeywordRow{}}
	hasCampaign := false
	domain := services.NormalizeDomain(project.URL)
	if h.seoRepo != nil {
		if campaign, _ := h.seoRepo.FindPositionTrackingCampaign(uint(projectID)); campaign != nil {
			hasCampaign = true
			domain = campaign.Domain
			if campaign.SnapshotJSON != "" {
				_ = json.Unmarshal([]byte(campaign.SnapshotJSON), &snap)
			}
		}
	}
	msg := "Market Sensor 0–10 is Not implemented. Personal figures use this project's Position Tracking snapshot."
	if !hasCampaign {
		msg = "Set up Position Tracking to see a Personal Score analog. Market Sensor 0–10 stays Not implemented."
	} else if len(snap.Keywords) == 0 {
		msg = "Position Tracking has no snapshot yet. Refresh ranks there. Market Sensor 0–10 stays Not implemented."
	}
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  hasCampaign && len(snap.Keywords) > 0,
		"configured": true,
		"domain":     domain,
		"source":     "position_tracking",
		"cached":     hasCampaign && snap.FetchedAt != nil,
		"fetched_at": snap.FetchedAt,
		"message":    msg,
		"reports":    sensor.BuildReports(limits, snap, hasCampaign),
	}, nil)
}

// SEOquake is the in-app page inspector analog. GET is cache-only unless fetch=1 or refresh=1.
func (h *SEOHandler) SEOquake(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	project, err := h.projectRepo.FindByIDAndUser(uint(projectID), userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}

	limits := seoquake.ForPlan(h.extrasPlanCode(userID), ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountPageInspectRequests(userID, startOfUTCDay())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}

	rawURL := strings.TrimSpace(c.Query("url"))
	if rawURL == "" {
		rawURL = strings.TrimSpace(c.Query("domain"))
	}
	if rawURL == "" {
		rawURL = project.URL
	}
	pageURL := normalizeInspectURL(rawURL)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	emptyPayload := func(message string) {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": h.crawlerService != nil,
			"url":        pageURL,
			"source":     "crawler",
			"cached":     false,
			"message":    message,
			"reports":    seoquake.BuildReports(limits, services.PageInspectResult{URL: pageURL}, seoquake.DomainPeek{}, false),
		}, nil)
	}

	if h.crawlerService == nil {
		emptyPayload("Page inspector is not available.")
		return
	}
	if pageURL == "" {
		emptyPayload("Enter a URL and click Inspect.")
		return
	}

	if !wantFetch {
		if cached, ok := h.cachedPageInspect(pageURL); ok {
			utils.Success(c, seoquakeJSON(limits, used, remaining, cached, h.domainPeek(cached.URL), true, "Cached on-page inspect. Click Inspect to use a daily request."), nil)
			return
		}
		emptyPayload("Click Inspect to crawl this URL. This uses one daily request; results cache 24 hours. This is not the SEOquake Chrome extension.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily page inspect limit reached (%d on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertPageInspectRequest(userID, pageURL)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadPageInspect(pageURL, refresh)
	if err != nil {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": true,
			"url":        pageURL,
			"source":     "crawler",
			"cached":     false,
			"message":    err.Error(),
			"reports":    seoquake.BuildReports(limits, services.PageInspectResult{URL: pageURL}, seoquake.DomainPeek{}, false),
		}, nil)
		return
	}
	msg := "On-page inspect from our crawler. Not the SEOquake Chrome extension."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you inspected."
	}
	utils.Success(c, seoquakeJSON(limits, used, remaining, result, h.domainPeek(result.URL), cached, msg), nil)
}

func seoquakeJSON(limits seoquake.Limits, used, remaining int, result services.PageInspectResult, peek seoquake.DomainPeek, cached bool, message string) gin.H {
	fetched := ""
	if !result.FetchedAt.IsZero() {
		fetched = result.FetchedAt.Format(time.RFC3339)
	}
	return gin.H{
		"limits":     limits,
		"used_today": used,
		"remaining":  remaining,
		"available":  result.HasAnyData(),
		"configured": true,
		"source":     result.Source,
		"url":        result.URL,
		"cached":     cached,
		"fetched_at": fetched,
		"message":    message,
		"reports":    seoquake.BuildReports(limits, result, peek, result.HasAnyData()),
	}
}

func (h *SEOHandler) cachedPageInspect(pageURL string) (services.PageInspectResult, bool) {
	key := normalizeInspectURL(pageURL)
	if key == "" || h.seoRepo == nil {
		return services.PageInspectResult{}, false
	}
	snap, err := h.seoRepo.FindVendorPageInspectSnapshot(key)
	if err != nil || snap == nil || snap.Payload == "" {
		return services.PageInspectResult{}, false
	}
	var cached services.PageInspectResult
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil || !cached.HasAnyData() {
		return services.PageInspectResult{}, false
	}
	return cached, true
}

func (h *SEOHandler) loadPageInspect(pageURL string, refresh bool) (services.PageInspectResult, bool, error) {
	key := normalizeInspectURL(pageURL)
	if key == "" {
		return services.PageInspectResult{}, false, fmt.Errorf("invalid URL")
	}
	if h.seoRepo != nil && !refresh {
		snap, err := h.seoRepo.FindVendorPageInspectSnapshot(key)
		if err == nil && snap != nil && time.Since(snap.FetchedAt) < vendorSnapshotTTL && snap.Payload != "" {
			var cached services.PageInspectResult
			if json.Unmarshal([]byte(snap.Payload), &cached) == nil && cached.HasAnyData() {
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] page inspect snapshot read: %v", err)
		}
	}
	if h.crawlerService == nil {
		return services.PageInspectResult{}, false, fmt.Errorf("page inspector is not available")
	}
	result, err := h.crawlerService.InspectOnPage(key)
	if err != nil {
		return services.PageInspectResult{}, false, err
	}
	if result == nil {
		return services.PageInspectResult{}, false, fmt.Errorf("empty inspect")
	}
	if result.Source == "" {
		result.Source = "crawler"
	}
	if h.seoRepo != nil && result.HasAnyData() {
		raw, _ := json.Marshal(result)
		_ = h.seoRepo.SaveVendorPageInspectSnapshot(&models.VendorPageInspectSnapshot{
			URL:       key,
			Source:    result.Source,
			Payload:   string(raw),
			FetchedAt: result.FetchedAt,
		})
	}
	return *result, false, nil
}

func (h *SEOHandler) domainPeek(pageURL string) seoquake.DomainPeek {
	host := services.NormalizeDomain(pageURL)
	if host == "" {
		return seoquake.DomainPeek{}
	}
	cached, ok := h.cachedDomainExplorer(host)
	if !ok {
		return seoquake.DomainPeek{}
	}
	return seoquake.DomainPeek{
		OrganicOK:   cached.OrganicOK,
		Organic:     cached.Organic,
		BacklinksOK: cached.BacklinksOK,
		Backlinks:   cached.Backlinks,
	}
}

func normalizeInspectURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return ""
	}
	u.Fragment = ""
	return u.String()
}

// SemrushRank is the Domain Rank analog. GET is cache-only unless fetch=1 or refresh=1.
// It never invents a Semrush Rank ordinal.
func (h *SEOHandler) SemrushRank(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	project, err := h.projectRepo.FindByIDAndUser(uint(projectID), userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}

	limits := domainrank.ForPlan(h.extrasPlanCode(userID), ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountDomainRankRequests(userID, startOfUTCDay())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}

	domain := c.Query("domain")
	if domain == "" {
		domain = project.URL
	}
	host := services.NormalizeDomain(domain)
	bulk := parseHostList(c.Query("targets"), limits.BulkTargets)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    domainrank.BuildReports(limits, domainrank.Snapshot{Domain: host}, nil, false),
		}, nil)
	}

	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if host == "" && len(bulk) == 0 {
		emptyPayload(true, "Enter a domain and click Analyze.")
		return
	}

	if !wantFetch {
		primary, list, ok := h.cachedDomainRank(host, bulk)
		if ok {
			utils.Success(c, domainRankJSON(limits, used, remaining, primary, list, true, "Cached DataForSEO Labs snapshot. Click Analyze to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Analyze to query DataForSEO Labs estimated traffic. This uses vendor credits and one daily request; results cache 24 hours. Semrush Rank (global ordinal) stays Not implemented.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Domain Rank limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		label := host
		if label == "" && len(bulk) > 0 {
			label = strings.Join(bulk, ",")
		}
		_ = h.seoRepo.InsertDomainRankRequest(userID, label)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	primary, list, cached, err := h.loadDomainRank(c.Request.Context(), host, bulk, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": true,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    domainrank.BuildReports(limits, domainrank.Snapshot{Domain: host}, nil, false),
		}, nil)
		return
	}
	msg := "DataForSEO Labs estimated traffic for Google United States. List rank is among the domains you entered, not Semrush Rank."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, domainRankJSON(limits, used, remaining, primary, list, cached, msg), nil)
}

func domainRankJSON(limits domainrank.Limits, used, remaining int, primary domainrank.Snapshot, list []domainrank.Snapshot, cached bool, message string) gin.H {
	has := primary.OrganicOK
	for _, s := range list {
		if s.OrganicOK {
			has = true
			break
		}
	}
	return gin.H{
		"limits":     limits,
		"used_today": used,
		"remaining":  remaining,
		"available":  has,
		"configured": true,
		"source":     "dataforseo",
		"domain":     primary.Domain,
		"cached":     cached,
		"message":    message,
		"reports":    domainrank.BuildReports(limits, primary, list, has),
	}
}

func (h *SEOHandler) cachedDomainRank(host string, bulk []string) (domainrank.Snapshot, []domainrank.Snapshot, bool) {
	hosts := rankHostList(host, bulk)
	if len(hosts) == 0 {
		return domainrank.Snapshot{}, nil, false
	}
	list := make([]domainrank.Snapshot, 0, len(hosts))
	var primary domainrank.Snapshot
	any := false
	for i, d := range hosts {
		snap := h.domainRankFromCache(d)
		if snap.OrganicOK {
			any = true
		}
		list = append(list, snap)
		if i == 0 {
			primary = snap
		}
	}
	return primary, list, any
}

func (h *SEOHandler) loadDomainRank(ctx context.Context, host string, bulk []string, refresh bool) (domainrank.Snapshot, []domainrank.Snapshot, bool, error) {
	hosts := rankHostList(host, bulk)
	if len(hosts) == 0 {
		return domainrank.Snapshot{}, nil, false, fmt.Errorf("invalid domain")
	}
	list := make([]domainrank.Snapshot, 0, len(hosts))
	live := 0
	allCached := true
	var primary domainrank.Snapshot
	for i, d := range hosts {
		snap := h.domainRankFromCache(d)
		needLive := refresh || !snap.OrganicOK
		if needLive && live < domainRankLiveFetchCap {
			result, cached, err := h.loadDomainExplorer(ctx, d, refresh)
			if err != nil && i == 0 && len(bulk) == 0 {
				return domainrank.Snapshot{Domain: d}, nil, false, err
			}
			if err == nil {
				snap = explorerToRankSnapshot(result, cached)
				if !cached {
					allCached = false
				}
			}
			live++
		} else if needLive {
			allCached = false
		}
		if i == 0 {
			primary = snap
		}
		list = append(list, snap)
	}
	return primary, list, allCached && primary.OrganicOK, nil
}

func (h *SEOHandler) domainRankFromCache(host string) domainrank.Snapshot {
	cached, ok := h.cachedDomainExplorer(host)
	if !ok {
		return domainrank.Snapshot{Domain: host}
	}
	return explorerToRankSnapshot(cached, true)
}

func explorerToRankSnapshot(r services.DomainExplorerResult, cached bool) domainrank.Snapshot {
	return domainrank.Snapshot{
		Domain:      r.Domain,
		Organic:     r.Organic,
		OrganicOK:   r.OrganicOK,
		Competitors: r.Competitors,
		Cached:      cached,
	}
}

func rankHostList(host string, bulk []string) []string {
	out := []string{}
	seen := map[string]bool{}
	add := func(d string) {
		h := services.NormalizeDomain(d)
		if h == "" || seen[h] {
			return
		}
		seen[h] = true
		out = append(out, h)
	}
	add(host)
	for _, d := range bulk {
		add(d)
	}
	return out
}
