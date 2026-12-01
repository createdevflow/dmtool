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

	"backend/internal/contentideas"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *SEOHandler) contentIdeasPlan(userID uint, isAdmin bool) (contentideas.TopicLimits, contentideas.TemplateLimits, contentideas.SWALimits) {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return contentideas.ForPlan(plan, isAdmin)
}

// TopicResearch is the Semrush-style Topic Research report.
// GET is cache-only unless fetch=1 or refresh=1. A billed search is lifetime
// (Free/SEO: 2) even on a 24h cache hit.
func (h *SEOHandler) TopicResearch(c *gin.Context) {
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

	topicLimits, _, _ := h.contentIdeasPlan(userID, ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountTopicResearchRequests(userID)
	}
	remaining := topicLimits.SearchesLifetime - used
	if topicLimits.Unlimited {
		remaining = -1
	} else if remaining < 0 {
		remaining = 0
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	seed := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(c.Query("q")))
	}
	competitor := services.NormalizeDomain(c.Query("competitor"))
	if competitor == "" {
		competitor = services.NormalizeDomain(c.Query("domain"))
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":        topicLimits,
			"used_lifetime": used,
			"remaining":     remaining,
			"available":     false,
			"configured":    configured,
			"keyword":       seed,
			"competitor":    competitor,
			"source":        "dataforseo",
			"cached":        false,
			"message":       message,
			"reports":       contentideas.BuildTopicReports(topicLimits, contentideas.TopicVendor{Seed: seed, Competitor: competitor}, false),
		}, nil)
	}

	if seed == "" {
		emptyPayload(h.dataForSEOReady(), "Enter a topic and click Search.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	if !wantFetch {
		result, ok := h.cachedTopicResearch(seed, competitor)
		if ok {
			utils.Success(c, topicJSON(topicLimits, used, remaining, result, true, "Cached DataForSEO snapshot. Click Search to use a lifetime request."), nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one lifetime request; results cache 24 hours.")
		return
	}

	if !topicLimits.Unlimited && used >= topicLimits.SearchesLifetime {
		utils.Forbidden(c, fmt.Sprintf("Topic Research lifetime limit reached (%d searches on %s).", topicLimits.SearchesLifetime, topicLimits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertTopicResearchRequest(userID, seed, competitor)
		used++
		remaining = topicLimits.SearchesLifetime - used
		if topicLimits.Unlimited {
			remaining = -1
		} else if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadTopicResearch(c.Request.Context(), seed, competitor, topicLimits.ResultsPerReport, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":        topicLimits,
			"used_lifetime": used,
			"remaining":     remaining,
			"available":     false,
			"configured":    true,
			"keyword":       seed,
			"competitor":    competitor,
			"source":        "dataforseo",
			"cached":        false,
			"message":       msg,
			"reports":       contentideas.BuildTopicReports(topicLimits, contentideas.TopicVendor{Seed: seed, Competitor: competitor}, false),
		}, nil)
		return
	}
	msg := "DataForSEO Labs leftover-word groups and depth-10 Google titles for United States. Not Google Search Console."
	if cached {
		msg = "Served from 24h cache. Lifetime request still counted because you searched."
	}
	utils.Success(c, topicJSON(topicLimits, used, remaining, result, cached, msg), nil)
}

func topicJSON(limits contentideas.TopicLimits, used, remaining int, result contentideas.TopicVendor, cached bool, message string) gin.H {
	return gin.H{
		"limits":        limits,
		"used_lifetime": used,
		"remaining":     remaining,
		"available":     result.HasAnyData(),
		"configured":    true,
		"source":        "dataforseo",
		"keyword":       result.Seed,
		"competitor":    result.Competitor,
		"cached":        cached,
		"fetched_at":    result.FetchedAt,
		"message":       message,
		"reports":       contentideas.BuildTopicReports(limits, result, result.HasAnyData()),
	}
}

func (h *SEOHandler) cachedTopicResearch(keyword, competitor string) (contentideas.TopicVendor, bool) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || h.seoRepo == nil {
		return contentideas.TopicVendor{}, false
	}
	snap, err := h.seoRepo.FindVendorTopicResearchSnapshot(kw, competitor, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return contentideas.TopicVendor{}, false
	}
	var cached contentideas.TopicVendor
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return contentideas.TopicVendor{}, false
	}
	if cached.Seed == "" {
		cached.Seed = kw
	}
	cached.Competitor = competitor
	return cached, true
}

func (h *SEOHandler) loadTopicResearch(ctx context.Context, seed, competitor string, limit int, refresh bool) (contentideas.TopicVendor, bool, error) {
	kw := strings.ToLower(strings.TrimSpace(seed))
	if kw == "" {
		return contentideas.TopicVendor{}, false, fmt.Errorf("invalid keyword")
	}
	if h.seoRepo != nil && !refresh {
		snapRow, err := h.seoRepo.FindVendorTopicResearchSnapshot(kw, competitor, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
			var cached contentideas.TopicVendor
			if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
				if cached.Seed == "" {
					cached.Seed = kw
				}
				cached.Competitor = competitor
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] topic research snapshot read: %v", err)
		}
	}
	if !h.dataForSEOReady() {
		return contentideas.TopicVendor{Seed: kw, Competitor: competitor}, false, services.ErrDataForSEONotConfigured
	}

	out := contentideas.TopicVendor{Seed: kw, Competitor: competitor}
	magic, err := h.dataForSEOSvc.KeywordMagic(ctx, kw, limit)
	if err != nil {
		return out, false, err
	}
	out.Magic = magic

	serp, serr := h.dataForSEOSvc.ContentIdeasSERP(ctx, kw, "desktop", 10)
	if serr == nil && serp.OK {
		out.Headlines = headlinesFromSERP(serp)
		out.HeadlinesOK = len(out.Headlines) > 0
	}

	if competitor != "" {
		ranked, rerr := h.dataForSEOSvc.RankedKeywordList(ctx, competitor, 15)
		if rerr == nil {
			out.CoveredOK = true
			for _, row := range ranked {
				if strings.TrimSpace(row.Keyword) != "" {
					out.CoveredKWs = append(out.CoveredKWs, strings.ToLower(strings.TrimSpace(row.Keyword)))
				}
			}
		}
	}

	now := time.Now().UTC()
	out.FetchedAt = now.Format(time.RFC3339)
	out.Magic.FetchedAt = now
	out.Magic.Seed = kw
	if h.seoRepo != nil {
		raw, _ := json.Marshal(out)
		_ = h.seoRepo.SaveVendorTopicResearchSnapshot(&models.VendorTopicResearchSnapshot{
			Keyword:      kw,
			Competitor:   competitor,
			LocationCode: services.DataForSEOLocation,
			LanguageCode: services.DataForSEOLanguage,
			Source:       "dataforseo",
			Payload:      string(raw),
			FetchedAt:    now,
		})
	}
	return out, false, nil
}

func headlinesFromSERP(res services.SERPKeywordResult) []contentideas.Headline {
	out := []contentideas.Headline{}
	for _, it := range res.Items {
		if strings.TrimSpace(it.Title) == "" && strings.TrimSpace(it.URL) == "" {
			continue
		}
		pos := it.RankGroup
		if pos == 0 {
			pos = it.RankAbsolute
		}
		out = append(out, contentideas.Headline{
			Title:    it.Title,
			URL:      it.URL,
			Domain:   it.Domain,
			Position: pos,
		})
		if len(out) >= 10 {
			break
		}
	}
	return out
}
