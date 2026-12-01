package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"backend/internal/keywordoverview"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// KeywordOverview is the Semrush-style Keyword Overview report.
// GET is cache-only unless fetch=1 or refresh=1. Vendor estimates never
// write into dashboard metrics. Daily Search caps follow Semrush.
func (h *SEOHandler) KeywordOverview(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	pid := uint(projectID)
	project, err := h.projectRepo.FindByIDAndUser(pid, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}

	limits := h.koLimits(userID, ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountKeywordOverviewRequests(userID, startOfUTCDay())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	bulkRaw := c.Query("keywords")
	seed := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(c.Query("q")))
	}

	if strings.TrimSpace(bulkRaw) != "" {
		h.keywordOverviewBulk(c, userID, limits, used, remaining, bulkRaw, wantFetch, refresh)
		return
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"keyword":    seed,
			"mode":       "overview",
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    keywordoverview.BuildReports(limits, keywordoverview.Snapshot{Keyword: seed}, nil, false),
			"bulk":       []keywordoverview.BulkRow{},
		}, nil)
	}

	if seed == "" {
		emptyPayload(h.dataForSEOReady(), "Enter a keyword and click Search.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	if !wantFetch {
		snap, ok := h.cachedKeywordOverview(seed)
		related, _ := h.cachedRelatedKeywords(seed)
		if ok {
			utils.Success(c, koJSON(limits, used, remaining, snap, related, true, "Cached DataForSEO Labs snapshot. Click Search to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Keyword Overview limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertKeywordOverviewRequest(userID, seed)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	snaps, cached, err := h.loadKeywordOverviewList(c.Request.Context(), []string{seed}, refresh)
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
			"keyword":    seed,
			"mode":       "overview",
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    keywordoverview.BuildReports(limits, keywordoverview.Snapshot{Keyword: seed}, nil, false),
			"bulk":       []keywordoverview.BulkRow{},
		}, nil)
		return
	}
	snap := keywordoverview.Snapshot{Keyword: seed}
	if len(snaps) > 0 {
		snap = snaps[0]
	}
	related, relCached, _ := h.loadRelatedKeywords(c.Request.Context(), seed, refresh)
	cached = cached && relCached
	msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, koJSON(limits, used, remaining, snap, related, cached, msg), nil)
}

func (h *SEOHandler) keywordOverviewBulk(c *gin.Context, userID uint, limits keywordoverview.Limits, used, remaining int, bulkRaw string, wantFetch, refresh bool) {
	list := splitKeywords(bulkRaw, limits.BulkMax)
	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"keyword":    "",
			"mode":       "bulk",
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    keywordoverview.BuildReports(limits, keywordoverview.Snapshot{}, nil, false),
			"bulk":       keywordoverview.BuildBulkRows(nil),
			"keywords":   list,
		}, nil)
	}
	if len(list) == 0 {
		emptyPayload(h.dataForSEOReady(), "Enter up to "+strconv.Itoa(limits.BulkMax)+" keywords, one per line.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if !wantFetch {
		snaps := make([]keywordoverview.Snapshot, 0, len(list))
		allCached := true
		for _, kw := range list {
			snap, ok := h.cachedKeywordOverview(kw)
			if !ok {
				allCached = false
				snaps = append(snaps, keywordoverview.Snapshot{Keyword: kw})
				continue
			}
			snaps = append(snaps, snap)
		}
		if allCached {
			utils.Success(c, gin.H{
				"limits":     limits,
				"used_today": used,
				"remaining":  remaining,
				"available":  true,
				"configured": true,
				"mode":       "bulk",
				"source":     "dataforseo",
				"cached":     true,
				"message":    "Cached DataForSEO Labs snapshot. Click Search to use a daily request.",
				"reports":    keywordoverview.BuildReports(limits, keywordoverview.Snapshot{}, nil, false),
				"bulk":       keywordoverview.BuildBulkRows(snaps),
				"keywords":   list,
			}, nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}
	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Keyword Overview limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		label := strings.Join(list, ",")
		if len(label) > 250 {
			label = label[:250]
		}
		_ = h.seoRepo.InsertKeywordOverviewRequest(userID, label)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}
	snaps, cached, err := h.loadKeywordOverviewList(c.Request.Context(), list, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		emptyPayload(true, msg)
		return
	}
	msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, gin.H{
		"limits":     limits,
		"used_today": used,
		"remaining":  remaining,
		"available":  true,
		"configured": true,
		"mode":       "bulk",
		"source":     "dataforseo",
		"cached":     cached,
		"message":    msg,
		"reports":    keywordoverview.BuildReports(limits, keywordoverview.Snapshot{}, nil, false),
		"bulk":       keywordoverview.BuildBulkRows(snaps),
		"keywords":   list,
	}, nil)
}

func koJSON(limits keywordoverview.Limits, used, remaining int, snap keywordoverview.Snapshot, related services.RelatedKeywordsResult, cached bool, message string) gin.H {
	rel := related.Related
	if rel == nil {
		rel = []services.RelatedKeyword{}
	}
	fetched := ""
	if !snap.FetchedAt.IsZero() {
		fetched = snap.FetchedAt.Format(time.RFC3339)
	}
	return gin.H{
		"limits":        limits,
		"used_today":    used,
		"remaining":     remaining,
		"available":     snap.Found,
		"configured":    true,
		"source":        "dataforseo",
		"keyword":       snap.Keyword,
		"mode":          "overview",
		"location_code": snap.LocationCode,
		"location_name": snap.LocationName,
		"language_code": snap.LanguageCode,
		"cached":        cached,
		"fetched_at":    fetched,
		"message":       message,
		"reports":       keywordoverview.BuildReports(limits, snap, rel, snap.Found),
		"bulk":          []keywordoverview.BulkRow{},
	}
}

func (h *SEOHandler) koLimits(userID uint, isAdmin bool) keywordoverview.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return keywordoverview.ForPlan(plan, isAdmin)
}

func (h *SEOHandler) cachedKeywordOverview(keyword string) (keywordoverview.Snapshot, bool) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || h.seoRepo == nil {
		return keywordoverview.Snapshot{}, false
	}
	snap, err := h.seoRepo.FindVendorKeywordOverviewSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return keywordoverview.Snapshot{}, false
	}
	var cached keywordoverview.Snapshot
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return keywordoverview.Snapshot{}, false
	}
	return cached, true
}

func (h *SEOHandler) loadKeywordOverviewList(ctx context.Context, keywords []string, refresh bool) ([]keywordoverview.Snapshot, bool, error) {
	out := make([]keywordoverview.Snapshot, 0, len(keywords))
	missing := []string{}
	allCached := true
	for _, raw := range keywords {
		kw := strings.ToLower(strings.TrimSpace(raw))
		if kw == "" {
			continue
		}
		if h.seoRepo != nil && !refresh {
			snapRow, err := h.seoRepo.FindVendorKeywordOverviewSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
			if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
				var cached keywordoverview.Snapshot
				if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
					out = append(out, cached)
					continue
				}
			} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Printf("[seo] keyword overview snapshot read: %v", err)
			}
		}
		allCached = false
		missing = append(missing, kw)
		out = append(out, keywordoverview.Snapshot{Keyword: kw})
	}
	if len(missing) == 0 {
		return out, true, nil
	}
	if !h.dataForSEOReady() {
		return out, false, services.ErrDataForSEONotConfigured
	}
	metrics, err := h.dataForSEOSvc.KeywordOverview(ctx, missing)
	if err != nil {
		return out, false, err
	}
	now := time.Now().UTC()
	byKW := map[string]keywordoverview.Snapshot{}
	for _, kw := range missing {
		snap := keywordoverview.Snapshot{
			Keyword:      kw,
			Found:        false,
			Source:       "dataforseo",
			LocationCode: services.DataForSEOLocation,
			LocationName: services.DataForSEOLocationName,
			LanguageCode: services.DataForSEOLanguage,
			FetchedAt:    now,
		}
		if m, ok := metrics[kw]; ok {
			snap.Found = true
			snap.Metrics = m
		}
		byKW[kw] = snap
		if h.seoRepo != nil {
			raw, _ := json.Marshal(snap)
			_ = h.seoRepo.SaveVendorKeywordOverviewSnapshot(&models.VendorKeywordOverviewSnapshot{
				Keyword:      kw,
				LocationCode: services.DataForSEOLocation,
				LanguageCode: services.DataForSEOLanguage,
				Source:       "dataforseo",
				Payload:      string(raw),
				FetchedAt:    now,
			})
		}
	}
	merged := make([]keywordoverview.Snapshot, 0, len(out))
	for _, snap := range out {
		if s, ok := byKW[snap.Keyword]; ok && snap.FetchedAt.IsZero() {
			merged = append(merged, s)
			continue
		}
		merged = append(merged, snap)
	}
	return merged, allCached, nil
}

func splitKeywords(raw string, max int) []string {
	if max <= 0 {
		max = 10
	}
	repl := strings.NewReplacer("\r\n", "\n", ",", "\n", ";", "\n")
	parts := strings.Split(repl.Replace(raw), "\n")
	seen := map[string]bool{}
	out := []string{}
	for _, p := range parts {
		kw := strings.ToLower(strings.TrimSpace(p))
		if kw == "" || seen[kw] {
			continue
		}
		seen[kw] = true
		out = append(out, kw)
		if len(out) >= max {
			break
		}
	}
	return out
}
