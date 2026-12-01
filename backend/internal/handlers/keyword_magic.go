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

	"backend/internal/keywordmagic"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// KeywordMagic is the Semrush-style Keyword Magic Tool report.
// GET is cache-only unless fetch=1 or refresh=1. Search counts a daily
// and hourly request even on a 24h cache hit. Vendor estimates never
// write into dashboard metrics.
func (h *SEOHandler) KeywordMagic(c *gin.Context) {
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

	limits := h.kmLimits(userID, ptIsAdmin(c))
	used := 0
	usedHour := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountKeywordMagicRequests(userID, startOfUTCDay())
		usedHour, _ = h.seoRepo.CountKeywordMagicRequests(userID, startOfUTCHour())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}
	remainingHour := limits.SeedsPerHour - usedHour
	if remainingHour < 0 {
		remainingHour = 0
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	seed := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(c.Query("q")))
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":         limits,
			"used_today":     used,
			"remaining":      remaining,
			"used_hour":      usedHour,
			"remaining_hour": remainingHour,
			"available":      false,
			"configured":     configured,
			"keyword":        seed,
			"source":         "dataforseo",
			"cached":         false,
			"message":        message,
			"reports":        keywordmagic.BuildReports(limits, services.KeywordMagicResult{Seed: seed}, false),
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
		result, ok := h.cachedKeywordMagic(seed)
		if ok {
			utils.Success(c, kmJSON(limits, used, remaining, usedHour, remainingHour, result, true, "Cached DataForSEO Labs snapshot. Click Search to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Keyword Magic Tool limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if usedHour >= limits.SeedsPerHour {
		utils.Forbidden(c, fmt.Sprintf("Hourly Keyword Magic Tool seed limit reached (%d seeds on %s).", limits.SeedsPerHour, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertKeywordMagicRequest(userID, seed)
		used++
		usedHour++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
		remainingHour = limits.SeedsPerHour - usedHour
		if remainingHour < 0 {
			remainingHour = 0
		}
	}

	result, cached, err := h.loadKeywordMagic(c.Request.Context(), seed, limits.ResultsPerReport, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":         limits,
			"used_today":     used,
			"remaining":      remaining,
			"used_hour":      usedHour,
			"remaining_hour": remainingHour,
			"available":      false,
			"configured":     true,
			"keyword":        seed,
			"source":         "dataforseo",
			"cached":         false,
			"message":        msg,
			"reports":        keywordmagic.BuildReports(limits, services.KeywordMagicResult{Seed: seed}, false),
		}, nil)
		return
	}
	msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, kmJSON(limits, used, remaining, usedHour, remainingHour, result, cached, msg), nil)
}

func kmJSON(limits keywordmagic.Limits, used, remaining, usedHour, remainingHour int, result services.KeywordMagicResult, cached bool, message string) gin.H {
	fetched := ""
	if !result.FetchedAt.IsZero() {
		fetched = result.FetchedAt.Format(time.RFC3339)
	}
	return gin.H{
		"limits":         limits,
		"used_today":     used,
		"remaining":      remaining,
		"used_hour":      usedHour,
		"remaining_hour": remainingHour,
		"available":      result.HasAnyData(),
		"configured":     true,
		"source":         "dataforseo",
		"keyword":        result.Seed,
		"location_code":  result.LocationCode,
		"location_name":  result.LocationName,
		"language_code":  result.LanguageCode,
		"cached":         cached,
		"fetched_at":     fetched,
		"message":        message,
		"reports":        keywordmagic.BuildReports(limits, result, result.HasAnyData()),
	}
}

func (h *SEOHandler) kmLimits(userID uint, isAdmin bool) keywordmagic.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return keywordmagic.ForPlan(plan, isAdmin)
}

func (h *SEOHandler) cachedKeywordMagic(keyword string) (services.KeywordMagicResult, bool) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || h.seoRepo == nil {
		return services.KeywordMagicResult{}, false
	}
	snap, err := h.seoRepo.FindVendorKeywordMagicSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return services.KeywordMagicResult{}, false
	}
	var cached services.KeywordMagicResult
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return services.KeywordMagicResult{}, false
	}
	if cached.Seed == "" {
		cached.Seed = kw
	}
	return cached, true
}

func (h *SEOHandler) loadKeywordMagic(ctx context.Context, seed string, limit int, refresh bool) (services.KeywordMagicResult, bool, error) {
	kw := strings.ToLower(strings.TrimSpace(seed))
	if kw == "" {
		return services.KeywordMagicResult{}, false, fmt.Errorf("invalid keyword")
	}
	if h.seoRepo != nil && !refresh {
		snapRow, err := h.seoRepo.FindVendorKeywordMagicSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
			var cached services.KeywordMagicResult
			if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
				if cached.Seed == "" {
					cached.Seed = kw
				}
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] keyword magic snapshot read: %v", err)
		}
	}
	if !h.dataForSEOReady() {
		return services.KeywordMagicResult{Seed: kw}, false, services.ErrDataForSEONotConfigured
	}
	result, err := h.dataForSEOSvc.KeywordMagic(ctx, kw, limit)
	if err != nil {
		return result, false, err
	}
	now := time.Now().UTC()
	result.FetchedAt = now
	result.Seed = kw
	if h.seoRepo != nil {
		raw, _ := json.Marshal(result)
		_ = h.seoRepo.SaveVendorKeywordMagicSnapshot(&models.VendorKeywordMagicSnapshot{
			Keyword:      kw,
			LocationCode: services.DataForSEOLocation,
			LanguageCode: services.DataForSEOLanguage,
			Source:       "dataforseo",
			Payload:      string(raw),
			FetchedAt:    now,
		})
	}
	return result, false, nil
}
