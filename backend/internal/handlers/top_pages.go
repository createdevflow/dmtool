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

	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/toppages"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TopPages is the Semrush-style Organic Rankings Pages report.
// GET is cache-only unless fetch=1 or refresh=1. Vendor estimates never
// write into dashboard metrics. Daily Search caps follow Semrush.
func (h *SEOHandler) TopPages(c *gin.Context) {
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

	limits := h.tpLimits(userID, ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountTopPagesRequests(userID, startOfUTCDay())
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
			"reports":    toppages.BuildReports(limits, services.TopPagesResult{Domain: host}, false, 0, false),
		}, nil)
	}

	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if host == "" {
		emptyPayload(true, "invalid domain")
		return
	}

	if !wantFetch {
		if cached, ok := h.cachedTopPages(host); ok {
			utils.Success(c, tpJSON(limits, used, remaining, cached, true, h.domainETV(host), "Cached DataForSEO Labs snapshot. Click Analyze to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Analyze to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Top Pages limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertTopPagesRequest(userID, host)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadTopPages(c.Request.Context(), host, limits.ResultsPerReport, refresh)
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
			"reports":    toppages.BuildReports(limits, services.TopPagesResult{Domain: host}, false, 0, false),
		}, nil)
		return
	}
	result.Cached = cached
	msg := "DataForSEO Labs relevant_pages for Google United States desktop. Not Google Search Console and not Traffic & Market clickstream."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, tpJSON(limits, used, remaining, result, cached, h.domainETV(host), msg), nil)
}

func tpJSON(limits toppages.Limits, used, remaining int, result services.TopPagesResult, cached bool, domainETV domainETV, message string) gin.H {
	return gin.H{
		"limits":        limits,
		"used_today":    used,
		"remaining":     remaining,
		"available":     result.HasAnyData(),
		"configured":    true,
		"source":        result.Source,
		"domain":        result.Domain,
		"location_code": result.LocationCode,
		"location_name": result.LocationName,
		"language_code": result.LanguageCode,
		"cached":        cached,
		"fetched_at":    result.FetchedAt.Format(time.RFC3339),
		"message":       message,
		"pages_ok":      result.PagesOK,
		"pages_error":   result.PagesError,
		"total_count":   result.TotalCount,
		"reports":       toppages.BuildReports(limits, result, result.HasAnyData(), domainETV.value, domainETV.ok),
	}
}

type domainETV struct {
	value float64
	ok    bool
}

func (h *SEOHandler) domainETV(host string) domainETV {
	cached, ok := h.cachedDomainExplorer(host)
	if !ok || !cached.OrganicOK {
		return domainETV{}
	}
	return domainETV{value: cached.Organic.ETV, ok: cached.Organic.ETV > 0}
}

func (h *SEOHandler) tpLimits(userID uint, isAdmin bool) toppages.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return toppages.ForPlan(plan, isAdmin)
}

func (h *SEOHandler) cachedTopPages(domain string) (services.TopPagesResult, bool) {
	host := services.NormalizeDomain(domain)
	if host == "" || h.seoRepo == nil {
		return services.TopPagesResult{}, false
	}
	snap, err := h.seoRepo.FindVendorTopPagesSnapshot(host, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return services.TopPagesResult{}, false
	}
	var cached services.TopPagesResult
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil || !cached.HasAnyData() {
		return services.TopPagesResult{}, false
	}
	cached.Cached = true
	return cached, true
}

func (h *SEOHandler) loadTopPages(ctx context.Context, domain string, limit int, refresh bool) (services.TopPagesResult, bool, error) {
	host := services.NormalizeDomain(domain)
	if host == "" {
		return services.TopPagesResult{}, false, fmt.Errorf("invalid domain")
	}
	if h.seoRepo != nil && !refresh {
		snap, err := h.seoRepo.FindVendorTopPagesSnapshot(host, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snap != nil && time.Since(snap.FetchedAt) < vendorSnapshotTTL && snap.Payload != "" {
			var cached services.TopPagesResult
			if json.Unmarshal([]byte(snap.Payload), &cached) == nil && cached.HasAnyData() {
				cached.Cached = true
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] top pages snapshot read: %v", err)
		}
	}

	result, err := h.dataForSEOSvc.TopPages(ctx, host, limit)
	if err != nil {
		return result, false, err
	}
	if h.seoRepo != nil && result.HasAnyData() {
		raw, _ := json.Marshal(result)
		_ = h.seoRepo.SaveVendorTopPagesSnapshot(&models.VendorTopPagesSnapshot{
			Domain:       result.Domain,
			LocationCode: result.LocationCode,
			LanguageCode: result.LanguageCode,
			Source:       result.Source,
			Payload:      string(raw),
			FetchedAt:    result.FetchedAt,
		})
	}
	return result, false, nil
}
