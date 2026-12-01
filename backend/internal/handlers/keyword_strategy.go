package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"backend/internal/keywordstrategy"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// KeywordStrategy is the Semrush-style Keyword Strategy Builder.
// GET is cache-only unless fetch=1 (Create) or refresh=1. Create counts a
// monthly structuring action even on a 24h cache hit. Vendor estimates
// never write into dashboard metrics.
func (h *SEOHandler) KeywordStrategy(c *gin.Context) {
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

	limits := h.ksLimits(userID, ptIsAdmin(c))
	used := 0
	usedRefresh := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountKeywordStrategyRequests(userID, startOfUTCMonth())
		usedRefresh, _ = h.seoRepo.SumKeywordStrategyRefreshUnits(userID, startOfUTCMonth())
	}
	remaining := limits.ActionsPerMonth - used
	if remaining < 0 {
		remaining = 0
	}
	remainingRefresh := limits.RefreshesPerMonth - usedRefresh
	if remainingRefresh < 0 {
		remainingRefresh = 0
	}

	lists := h.ksLists(userID, pid)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	var current *models.KeywordStrategyList
	if rawID := strings.TrimSpace(c.Query("list_id")); rawID != "" {
		id64, _ := strconv.ParseUint(rawID, 10, 32)
		if id64 > 0 && h.seoRepo != nil {
			current, _ = h.seoRepo.FindKeywordStrategyList(uint(id64), userID)
		}
	}

	seeds := keywordstrategy.ParseSeeds(c.Query("seeds"), limits.SeedsMax)
	if len(seeds) == 0 {
		seeds = keywordstrategy.ParseSeeds(c.Query("keyword"), limits.SeedsMax)
	}
	if len(seeds) == 0 && current != nil {
		seeds = keywordstrategy.ParseSeeds(current.Seeds, limits.SeedsMax)
	}
	joined := keywordstrategy.JoinSeeds(seeds)
	primary := ""
	if len(seeds) > 0 {
		primary = seeds[0]
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, ksJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, services.KeywordMagicResult{Seed: primary}, false, configured, message, false), nil)
	}

	if primary == "" {
		emptyPayload(h.dataForSEOReady(), "Enter up to 5 seed keywords and click Create.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	if !wantFetch {
		result, ok := h.cachedKeywordMagic(primary)
		if ok {
			msg := "Cached DataForSEO Labs snapshot. Click Create to use a monthly structuring action."
			utils.Success(c, ksJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, result, true, true, msg, result.HasAnyData()), nil)
			return
		}
		emptyPayload(true, "Click Create to query DataForSEO. This uses vendor credits and one monthly structuring action; results cache 24 hours.")
		return
	}

	if refresh {
		units := limits.ResultsPerList
		if units <= 0 {
			units = 1
		}
		if usedRefresh+units > limits.RefreshesPerMonth {
			utils.Forbidden(c, fmt.Sprintf("Monthly Keyword Strategy Builder refresh limit reached (%d on %s).", limits.RefreshesPerMonth, limits.PlanLabel))
			return
		}
		if h.seoRepo != nil {
			_ = h.seoRepo.InsertKeywordStrategyRefresh(userID, units)
			usedRefresh += units
			remainingRefresh = limits.RefreshesPerMonth - usedRefresh
			if remainingRefresh < 0 {
				remainingRefresh = 0
			}
		}
	} else {
		if limits.ActionsPerMonth <= 0 || used >= limits.ActionsPerMonth {
			utils.Forbidden(c, fmt.Sprintf("Monthly Keyword Strategy Builder limit reached (%d structuring actions on %s).", limits.ActionsPerMonth, limits.PlanLabel))
			return
		}
		if h.seoRepo != nil {
			_ = h.seoRepo.InsertKeywordStrategyRequest(userID, joined)
			used++
			remaining = limits.ActionsPerMonth - used
			if remaining < 0 {
				remaining = 0
			}
		}
	}

	capN := limits.ResultsPerList
	if capN <= 0 {
		capN = 50
	}
	result, cached, err := h.loadKeywordMagic(c.Request.Context(), primary, capN, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, ksJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, services.KeywordMagicResult{Seed: primary}, false, true, msg, false), nil)
		return
	}

	if !refresh && h.seoRepo != nil && current == nil {
		name := primary
		if len(seeds) > 1 {
			name = joined
		}
		row := &models.KeywordStrategyList{
			UserID:       userID,
			ProjectID:    pid,
			Name:         name,
			Seeds:        joined,
			PrimarySeed:  primary,
			KeywordCount: len(result.Suggestions) + len(result.Related),
		}
		if row.KeywordCount > capN {
			row.KeywordCount = capN
		}
		_ = h.seoRepo.SaveKeywordStrategyList(row)
		current = row
		lists = h.ksLists(userID, pid)
	} else if current != nil && h.seoRepo != nil {
		n := len(result.Suggestions) + len(result.Related)
		if n > capN {
			n = capN
		}
		current.KeywordCount = n
		_ = h.seoRepo.SaveKeywordStrategyList(current)
		lists = h.ksLists(userID, pid)
	}

	msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console. Topics are leftover-word groups, not Semrush SERP-overlap clusters."
	if cached {
		msg = "Served from 24h cache. Monthly structuring action still counted because you created a list."
	}
	if refresh && cached {
		msg = "Served from 24h cache after refresh."
	}
	utils.Success(c, ksJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, result, cached, true, msg, result.HasAnyData()), nil)
}

func (h *SEOHandler) ksLists(userID, projectID uint) []models.KeywordStrategyList {
	if h.seoRepo == nil {
		return []models.KeywordStrategyList{}
	}
	rows, err := h.seoRepo.ListKeywordStrategyLists(userID, projectID)
	if err != nil || rows == nil {
		return []models.KeywordStrategyList{}
	}
	return rows
}

func ksJSON(
	limits keywordstrategy.Limits,
	used, remaining, usedRefresh, remainingRefresh int,
	lists []models.KeywordStrategyList,
	current *models.KeywordStrategyList,
	result services.KeywordMagicResult,
	cached, configured bool,
	message string,
	available bool,
) gin.H {
	if lists == nil {
		lists = []models.KeywordStrategyList{}
	}
	fetched := ""
	if !result.FetchedAt.IsZero() {
		fetched = result.FetchedAt.Format(time.RFC3339)
	}
	var list any
	if current != nil {
		list = current
	}
	return gin.H{
		"limits":            limits,
		"used_month":        used,
		"remaining":         remaining,
		"used_refreshes":    usedRefresh,
		"remaining_refresh": remainingRefresh,
		"available":         available,
		"configured":        configured,
		"source":            "dataforseo",
		"seeds":             result.Seed,
		"keyword":           result.Seed,
		"location_code":     result.LocationCode,
		"location_name":     result.LocationName,
		"language_code":     result.LanguageCode,
		"cached":            cached,
		"fetched_at":        fetched,
		"message":           message,
		"lists":             lists,
		"list":              list,
		"reports":           keywordstrategy.BuildReports(limits, result, available),
	}
}

func (h *SEOHandler) ksLimits(userID uint, isAdmin bool) keywordstrategy.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return keywordstrategy.ForPlan(plan, isAdmin)
}
