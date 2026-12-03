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

	"backend/internal/aivisibility"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PromptResearch is the Semrush-style Prompt Research analog.
// GET is cache-only unless fetch=1 or refresh=1. Search counts a daily
// request even on a 24h cache hit.
func (h *SEOHandler) PromptResearch(c *gin.Context) {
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

	limits := aivisibility.ForPlan(h.extrasPlanCode(userID), ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountPromptResearchRequests(userID, startOfUTCDay())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	seed := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(c.Query("q")))
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     limits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"keyword":    seed,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    aivisibility.BuildPromptReports(limits, services.PromptResearchResult{Seed: seed}, false),
		}, nil)
	}

	if seed == "" {
		emptyPayload(h.dataForSEOReady(), "Enter a prompt or topic and click Search.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	if !wantFetch {
		result, ok := h.cachedPromptResearch(seed)
		if ok {
			utils.Success(c, promptJSON(limits, used, remaining, result, true, "Cached DataForSEO snapshot. Click Search to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Prompt Research limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertPromptResearchRequest(userID, seed)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadPromptResearch(c.Request.Context(), seed, limits.ResultsPerReport, refresh)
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
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    aivisibility.BuildPromptReports(limits, services.PromptResearchResult{Seed: seed}, false),
		}, nil)
		return
	}
	msg := "DataForSEO AI keyword volume and LLM Mentions for Google AI Overviews and ChatGPT (United States, English). Related rows are Labs Google volume. Topic Difficulty stays Not implemented."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, promptJSON(limits, used, remaining, result, cached, msg), nil)
}

func promptJSON(limits aivisibility.Limits, used, remaining int, result services.PromptResearchResult, cached bool, message string) gin.H {
	fetched := ""
	if !result.FetchedAt.IsZero() {
		fetched = result.FetchedAt.Format(time.RFC3339)
	}
	return gin.H{
		"limits":        limits,
		"used_today":    used,
		"remaining":     remaining,
		"available":     result.HasAnyData(),
		"configured":    true,
		"source":        "dataforseo",
		"keyword":       result.Seed,
		"location_code": result.LocationCode,
		"location_name": result.LocationName,
		"language_code": result.LanguageCode,
		"cached":        cached,
		"fetched_at":    fetched,
		"message":       message,
		"reports":       aivisibility.BuildPromptReports(limits, result, result.HasAnyData()),
	}
}

func (h *SEOHandler) cachedPromptResearch(keyword string) (services.PromptResearchResult, bool) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || h.seoRepo == nil {
		return services.PromptResearchResult{}, false
	}
	snap, err := h.seoRepo.FindVendorPromptResearchSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return services.PromptResearchResult{}, false
	}
	var cached services.PromptResearchResult
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return services.PromptResearchResult{}, false
	}
	if cached.Seed == "" {
		cached.Seed = kw
	}
	return cached, true
}

func (h *SEOHandler) loadPromptResearch(ctx context.Context, seed string, limit int, refresh bool) (services.PromptResearchResult, bool, error) {
	kw := strings.ToLower(strings.TrimSpace(seed))
	if kw == "" {
		return services.PromptResearchResult{}, false, fmt.Errorf("invalid keyword")
	}
	if h.seoRepo != nil && !refresh {
		snapRow, err := h.seoRepo.FindVendorPromptResearchSnapshot(kw, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
			var cached services.PromptResearchResult
			if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
				if cached.Seed == "" {
					cached.Seed = kw
				}
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] prompt research snapshot read: %v", err)
		}
	}
	if !h.dataForSEOReady() {
		return services.PromptResearchResult{Seed: kw}, false, services.ErrDataForSEONotConfigured
	}
	result, err := h.dataForSEOSvc.PromptResearch(ctx, kw, limit)
	if err != nil {
		return result, false, err
	}
	now := time.Now().UTC()
	result.FetchedAt = now
	result.Seed = kw
	if h.seoRepo != nil {
		raw, _ := json.Marshal(result)
		_ = h.seoRepo.SaveVendorPromptResearchSnapshot(&models.VendorPromptResearchSnapshot{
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

// BrandPerformance is the Semrush-style Brand Performance analog.
// Mentions and citations reuse the AI Visibility cache. Share of Voice,
// sentiment, Perception, and Questions stay Not implemented.
func (h *SEOHandler) BrandPerformance(c *gin.Context) {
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

	limits := aivisibility.ForPlan(h.extrasPlanCode(userID), ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountBrandPerformanceRequests(userID, startOfUTCDay())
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
			"reports":    aivisibility.BuildBrandReports(limits, services.AIVisibilityResult{}, false),
		}, nil)
	}

	if host == "" {
		emptyPayload(h.dataForSEOReady(), "Enter a domain and click Look up.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	if !wantFetch {
		if cached, ok := h.cachedAIVisibility(host); ok {
			utils.Success(c, brandJSON(limits, used, remaining, cached, true, "Cached LLM Mentions from AI Visibility. Click Look up to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Look up to query DataForSEO LLM Mentions. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Brand Performance limit reached (%d lookups on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertBrandPerformanceRequest(userID, host)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadAIVisibility(c.Request.Context(), host, refresh)
	if err != nil {
		msg := err.Error()
		if errors.Is(err, services.ErrDataForSEONotConfigured) || strings.Contains(msg, "not connected") {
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
			"reports":    aivisibility.BuildBrandReports(limits, services.AIVisibilityResult{}, false),
		}, nil)
		return
	}
	msg := "Mention and citation counts reuse DataForSEO LLM Mentions (Google AI Overviews and ChatGPT, United States, English). Share of Voice, sentiment, Perception, and Questions stay Not implemented."
	if cached {
		msg = "Served from 24h AI Visibility cache. Daily request still counted because you looked up."
	}
	utils.Success(c, brandJSON(limits, used, remaining, result, cached, msg), nil)
}

func brandJSON(limits aivisibility.Limits, used, remaining int, result services.AIVisibilityResult, cached bool, message string) gin.H {
	fetched := ""
	if !result.FetchedAt.IsZero() {
		fetched = result.FetchedAt.Format(time.RFC3339)
	}
	return gin.H{
		"limits":        limits,
		"used_today":    used,
		"remaining":     remaining,
		"available":     result.HasAnyData(),
		"configured":    true,
		"source":        "dataforseo",
		"domain":        result.Domain,
		"location_code": result.LocationCode,
		"location_name": result.LocationName,
		"language_code": result.LanguageCode,
		"cached":        cached,
		"fetched_at":    fetched,
		"message":       message,
		"reports":       aivisibility.BuildBrandReports(limits, result, result.HasAnyData()),
	}
}
