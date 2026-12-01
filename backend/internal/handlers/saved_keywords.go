package handlers

import (
	"fmt"
	"strconv"
	"strings"

	"backend/internal/models"
	"backend/internal/savedkeywords"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// SavedKeywords is the Semrush-style Saved Keywords list workspace.
// GET is cache-only unless fetch=1 (Add / Create list) or refresh=1.
// Adding keywords counts a daily request even on a 24h cache hit.
// Creating an empty list does not count. Vendor estimates never write
// into dashboard metrics.
func (h *SEOHandler) SavedKeywords(c *gin.Context) {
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

	limits := h.skLimits(userID, ptIsAdmin(c))
	used := 0
	usedRefresh := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountSavedKeywordRequests(userID, startOfUTCDay())
		usedRefresh, _ = h.seoRepo.SumSavedKeywordRefreshUnits(userID, startOfUTCMonth())
	}
	remaining := limits.AddsPerDay - used
	if remaining < 0 {
		remaining = 0
	}
	remainingRefresh := limits.RefreshesPerMonth - usedRefresh
	if remainingRefresh < 0 {
		remainingRefresh = 0
	}

	lists := h.skLists(userID, pid)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	name := strings.TrimSpace(c.Query("name"))
	commonTags := savedkeywords.ParseTags(c.Query("tags"))

	var current *models.SavedKeywordList
	if rawID := strings.TrimSpace(c.Query("list_id")); rawID != "" {
		id64, _ := strconv.ParseUint(rawID, 10, 32)
		if id64 > 0 && h.seoRepo != nil {
			current, _ = h.seoRepo.FindSavedKeywordList(uint(id64), userID)
			if current != nil && current.ProjectID != pid {
				current = nil
			}
		}
	}

	incoming := savedkeywords.ParseKeywordLines(c.Query("keywords"), limits.KeywordsPerAdd)
	for i := range incoming {
		incoming[i].Tags = savedkeywords.ParseTags(savedkeywords.JoinTags(append(incoming[i].Tags, commonTags...)))
	}

	items := h.skItems(current)
	emptyPayload := func(configured bool, message string) {
		utils.Success(c, skJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, items, false, configured, message), nil)
	}

	if !wantFetch {
		msg := "Open a list or add keywords. Add uses a daily request and Labs; opening a list does not."
		if current != nil {
			msg = "Stored list. Click Add keywords to fetch Labs metrics or Update metrics to refresh."
		}
		utils.Success(c, skJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, items, false, h.dataForSEOReady(), msg), nil)
		return
	}

	if refresh {
		if current == nil {
			emptyPayload(h.dataForSEOReady(), "Open a list before updating metrics.")
			return
		}
		if limits.RefreshesPerMonth <= 0 {
			utils.Forbidden(c, fmt.Sprintf("Saved Keywords metric refresh is not included on %s.", limits.PlanLabel))
			return
		}
		kws := make([]string, 0, len(items))
		if len(incoming) > 0 {
			for _, in := range incoming {
				kws = append(kws, in.Keyword)
			}
		} else {
			for _, it := range items {
				kws = append(kws, it.Keyword)
			}
		}
		if len(kws) == 0 {
			emptyPayload(h.dataForSEOReady(), "This list has no keywords to refresh.")
			return
		}
		units := len(kws)
		if usedRefresh+units > limits.RefreshesPerMonth {
			utils.Forbidden(c, fmt.Sprintf("Monthly Saved Keywords refresh limit reached (%d on %s).", limits.RefreshesPerMonth, limits.PlanLabel))
			return
		}
		if !h.dataForSEOReady() {
			emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
			return
		}
		if h.seoRepo != nil {
			_ = h.seoRepo.InsertSavedKeywordRefresh(userID, units)
			usedRefresh += units
			remainingRefresh = limits.RefreshesPerMonth - usedRefresh
			if remainingRefresh < 0 {
				remainingRefresh = 0
			}
		}
		snaps, cached, err := h.loadKeywordOverviewList(c.Request.Context(), kws, true)
		if err != nil {
			msg := err.Error()
			if strings.Contains(msg, "not connected") {
				emptyPayload(false, "DataForSEO is not connected.")
				return
			}
			emptyPayload(true, msg)
			return
		}
		byKW := map[string]models.SavedKeywordItem{}
		for _, it := range items {
			byKW[it.Keyword] = it
		}
		for _, snap := range snaps {
			tags := []string{}
			if existing, ok := byKW[snap.Keyword]; ok {
				tags = savedkeywords.ParseTags(existing.Tags)
			}
			row := savedkeywords.ItemFromSnapshot(current.ID, userID, snap, tags)
			if existing, ok := byKW[snap.Keyword]; ok {
				row.ID = existing.ID
				row.CreatedAt = existing.CreatedAt
			}
			if h.seoRepo != nil {
				_ = h.seoRepo.SaveSavedKeywordItem(&row)
			}
			byKW[snap.Keyword] = row
		}
		items = h.skItems(current)
		msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console."
		if cached {
			msg = "Served from 24h cache after refresh. Monthly refresh units still counted."
		}
		utils.Success(c, skJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, items, cached, true, msg), nil)
		return
	}

	if len(incoming) == 0 {
		if name == "" {
			emptyPayload(h.dataForSEOReady(), "Enter a list name to create an empty list, or paste keywords and click Add keywords.")
			return
		}
		if h.seoRepo != nil {
			row := &models.SavedKeywordList{UserID: userID, ProjectID: pid, Name: name}
			_ = h.seoRepo.SaveSavedKeywordList(row)
			current = row
			lists = h.skLists(userID, pid)
		}
		emptyPayload(h.dataForSEOReady(), "Empty list created. Add keywords to fetch Labs metrics.")
		return
	}

	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if used >= limits.AddsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Saved Keywords add limit reached (%d on %s).", limits.AddsPerDay, limits.PlanLabel))
		return
	}
	joined := make([]string, 0, len(incoming))
	for _, in := range incoming {
		joined = append(joined, in.Keyword)
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertSavedKeywordRequest(userID, strings.Join(joined, ","))
		used++
		remaining = limits.AddsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}
	if current == nil {
		listName := name
		if listName == "" {
			listName = incoming[0].Keyword
		}
		row := &models.SavedKeywordList{UserID: userID, ProjectID: pid, Name: listName}
		if h.seoRepo != nil {
			_ = h.seoRepo.SaveSavedKeywordList(row)
			current = row
		}
	}
	if current == nil {
		emptyPayload(true, "Could not save the list.")
		return
	}
	existing := map[string]models.SavedKeywordItem{}
	for _, it := range items {
		existing[it.Keyword] = it
	}
	toFetch := []string{}
	for _, in := range incoming {
		if _, ok := existing[in.Keyword]; ok {
			continue
		}
		toFetch = append(toFetch, in.Keyword)
	}
	if current.KeywordCount+len(toFetch) > limits.ListCapacity {
		utils.Forbidden(c, fmt.Sprintf("This list can hold %d keywords.", limits.ListCapacity))
		return
	}
	if len(toFetch) == 0 {
		lists = h.skLists(userID, pid)
		utils.Success(c, skJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, items, true, true, "Those keywords are already in the list. Daily add still counted."), nil)
		return
	}
	snaps, cached, err := h.loadKeywordOverviewList(c.Request.Context(), toFetch, false)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		emptyPayload(true, msg)
		return
	}
	tagBy := map[string][]string{}
	for _, in := range incoming {
		tagBy[in.Keyword] = in.Tags
	}
	for _, snap := range snaps {
		row := savedkeywords.ItemFromSnapshot(current.ID, userID, snap, tagBy[snap.Keyword])
		if h.seoRepo != nil {
			_ = h.seoRepo.SaveSavedKeywordItem(&row)
		}
	}
	items = h.skItems(current)
	if h.seoRepo != nil {
		current.KeywordCount = len(items)
		_ = h.seoRepo.SaveSavedKeywordList(current)
		lists = h.skLists(userID, pid)
	}
	msg := "DataForSEO Labs estimates for Google United States. Not Google Search Console. Top Competitors stay Not implemented."
	if cached {
		msg = "Served from 24h cache. Daily add still counted because you added keywords."
	}
	utils.Success(c, skJSON(limits, used, remaining, usedRefresh, remainingRefresh, lists, current, items, cached, true, msg), nil)
}

func (h *SEOHandler) skLists(userID, projectID uint) []models.SavedKeywordList {
	if h.seoRepo == nil {
		return []models.SavedKeywordList{}
	}
	rows, err := h.seoRepo.ListSavedKeywordLists(userID, projectID)
	if err != nil || rows == nil {
		return []models.SavedKeywordList{}
	}
	return rows
}

func (h *SEOHandler) skItems(list *models.SavedKeywordList) []models.SavedKeywordItem {
	if list == nil || h.seoRepo == nil {
		return []models.SavedKeywordItem{}
	}
	rows, err := h.seoRepo.ListSavedKeywordItems(list.ID, list.UserID)
	if err != nil || rows == nil {
		return []models.SavedKeywordItem{}
	}
	return rows
}

func skJSON(
	limits savedkeywords.Limits,
	used, remaining, usedRefresh, remainingRefresh int,
	lists []models.SavedKeywordList,
	current *models.SavedKeywordList,
	items []models.SavedKeywordItem,
	cached, configured bool,
	message string,
) gin.H {
	if lists == nil {
		lists = []models.SavedKeywordList{}
	}
	reports := savedkeywords.BuildReports(limits, items)
	var list any
	if current != nil {
		list = current
	}
	return gin.H{
		"limits":            limits,
		"used_today":        used,
		"remaining":         remaining,
		"used_refreshes":    usedRefresh,
		"remaining_refresh": remainingRefresh,
		"available":         reports.KeywordCount > 0,
		"configured":        configured,
		"source":            "dataforseo",
		"cached":            cached,
		"message":           message,
		"lists":             lists,
		"list":              list,
		"reports":           reports,
	}
}

func (h *SEOHandler) skLimits(userID uint, isAdmin bool) savedkeywords.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return savedkeywords.ForPlan(plan, isAdmin)
}
