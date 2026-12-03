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

	"backend/internal/contenttoolkit"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *SEOHandler) contentToolkitLimits(userID uint, isAdmin bool) contenttoolkit.Limits {
	return contenttoolkit.ForPlan(h.extrasPlanCode(userID), isAdmin)
}

func (h *SEOHandler) contentToolkitUsage(userID uint, limits contenttoolkit.Limits) (used, remaining, llmUsed, llmRemaining int) {
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountContentToolkitRequests(userID, startOfUTCDay())
		llmUsed, _ = h.seoRepo.CountContentToolkitLLMRequests(userID, startOfUTCDay())
	}
	remaining = limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}
	llmRemaining = limits.LLMDraftsPerDay - llmUsed
	if llmRemaining < 0 {
		llmRemaining = 0
	}
	return
}

func draftJSON(d models.ContentToolkitDraft) gin.H {
	return gin.H{
		"id":         d.ID,
		"kind":       d.Kind,
		"title":      d.Title,
		"body":       d.Body,
		"keyword":    d.Keyword,
		"format":     d.Format,
		"project_id": d.ProjectID,
		"updated_at": d.UpdatedAt,
	}
}

func (h *SEOHandler) requireContentProject(c *gin.Context) (*models.Project, uint, bool) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		projectIDStr = c.PostForm("project_id")
	}
	if projectIDStr == "" && c.Request.Method != httpMethodGet {
		// JSON body may carry project_id; callers that bind JSON do their own check.
		return nil, userID, false
	}
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return nil, userID, false
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	project, err := h.projectRepo.FindByIDAndUser(uint(projectID), userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return nil, userID, false
	}
	return project, userID, true
}

const httpMethodGet = "GET"

// ContentDashboard is the Semrush Content Toolkit hub.
func (h *SEOHandler) ContentDashboard(c *gin.Context) {
	project, userID, ok := h.requireContentProject(c)
	if !ok {
		return
	}
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	used, remaining, llmUsed, llmRemaining := h.contentToolkitUsage(userID, limits)
	drafts := []models.ContentToolkitDraft{}
	if h.seoRepo != nil {
		drafts, _ = h.seoRepo.ListContentToolkitDrafts(userID, project.ID, 10)
	}
	rows := make([]gin.H, 0, len(drafts))
	for _, d := range drafts {
		rows = append(rows, draftJSON(d))
	}
	utils.Success(c, gin.H{
		"limits":         limits,
		"used":           used,
		"remaining":      remaining,
		"llm_used":       llmUsed,
		"llm_remaining":  llmRemaining,
		"configured":     h.dataForSEOReady(),
		"llm_configured": h.openai != nil,
		"drafts":         rows,
		"honesty":        "Create / Optimize / Repurpose are the Semrush Content Dashboard cards. Topic Finder and SEO Brief use DataForSEO. Article and Repurpose need a configured LLM. Content Score, Topic Rotation, WordPress, Mailchimp, Canva, and Unsplash stay Not implemented.",
	}, nil)
}

// ContentMyContent lists stored drafts.
func (h *SEOHandler) ContentMyContent(c *gin.Context) {
	project, userID, ok := h.requireContentProject(c)
	if !ok {
		return
	}
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	drafts := []models.ContentToolkitDraft{}
	if h.seoRepo != nil {
		drafts, _ = h.seoRepo.ListContentToolkitDrafts(userID, project.ID, limits.ResultsPerReport)
	}
	rows := make([]gin.H, 0, len(drafts))
	for _, d := range drafts {
		rows = append(rows, draftJSON(d))
	}
	utils.Success(c, gin.H{
		"limits":  limits,
		"drafts":  rows,
		"honesty": "My Content lists drafts stored in DMTool. Semrush boards, approvals, and WordPress publish stay Not implemented.",
	}, nil)
}

// ContentTopicFinder is the Semrush Topic Finder analog.
// GET is cache-only unless fetch=1 or refresh=1. Search counts a daily request even on a 24h cache hit.
func (h *SEOHandler) ContentTopicFinder(c *gin.Context) {
	h.contentToolkitLookup(c, "topic_finder")
}

// ContentSEOBrief is the Semrush SEO Brief Generator analog.
func (h *SEOHandler) ContentSEOBrief(c *gin.Context) {
	h.contentToolkitLookup(c, "seo_brief")
}

func (h *SEOHandler) contentToolkitLookup(c *gin.Context, kind string) {
	project, userID, ok := h.requireContentProject(c)
	if !ok {
		return
	}
	_ = project
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	used, remaining, _, _ := h.contentToolkitUsage(userID, limits)

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	seed := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(c.Query("q")))
	}

	emptyPayload := func(configured bool, message string) {
		v := contenttoolkit.ToolkitVendor{Seed: seed}
		payload := gin.H{
			"limits":     limits,
			"used":       used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"keyword":    seed,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"kind":       kind,
		}
		if kind == "seo_brief" {
			payload["reports"] = contenttoolkit.BuildBrief(limits, v, false)
		} else {
			payload["reports"] = contenttoolkit.BuildTopicFinder(limits, v, false)
		}
		utils.Success(c, payload, nil)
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
		result, hit := h.cachedContentToolkit(kind, seed)
		if hit {
			msg := "Cached DataForSEO snapshot. Click Search to use a daily request."
			utils.Success(c, contentToolkitJSON(kind, limits, used, remaining, result, true, msg), nil)
			return
		}
		emptyPayload(true, "Click Search to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Content Toolkit limit reached (%d searches on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertContentToolkitRequest(userID, kind, seed)
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadContentToolkit(c.Request.Context(), kind, seed, limits.ResultsPerReport, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		emptyPayload(true, msg)
		return
	}
	msg := "DataForSEO Labs related keywords and depth-10 Google titles for United States. Not Google Search Console."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, contentToolkitJSON(kind, limits, used, remaining, result, cached, msg), nil)
}

func contentToolkitJSON(kind string, limits contenttoolkit.Limits, used, remaining int, result contenttoolkit.ToolkitVendor, cached bool, message string) gin.H {
	out := gin.H{
		"limits":     limits,
		"used":       used,
		"remaining":  remaining,
		"available":  result.HasAnyData(),
		"configured": true,
		"source":     "dataforseo",
		"keyword":    result.Seed,
		"cached":     cached,
		"fetched_at": result.FetchedAt,
		"message":    message,
		"kind":       kind,
	}
	if kind == "seo_brief" {
		out["reports"] = contenttoolkit.BuildBrief(limits, result, result.HasAnyData())
	} else {
		out["reports"] = contenttoolkit.BuildTopicFinder(limits, result, result.HasAnyData())
	}
	return out
}

func (h *SEOHandler) cachedContentToolkit(kind, keyword string) (contenttoolkit.ToolkitVendor, bool) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw == "" || h.seoRepo == nil {
		return contenttoolkit.ToolkitVendor{}, false
	}
	snap, err := h.seoRepo.FindVendorContentToolkitSnapshot(kind, kw, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return contenttoolkit.ToolkitVendor{}, false
	}
	var cached contenttoolkit.ToolkitVendor
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return contenttoolkit.ToolkitVendor{}, false
	}
	if cached.Seed == "" {
		cached.Seed = kw
	}
	return cached, true
}

func (h *SEOHandler) loadContentToolkit(ctx context.Context, kind, seed string, limit int, refresh bool) (contenttoolkit.ToolkitVendor, bool, error) {
	kw := strings.ToLower(strings.TrimSpace(seed))
	if kw == "" {
		return contenttoolkit.ToolkitVendor{}, false, fmt.Errorf("invalid keyword")
	}
	if h.seoRepo != nil && !refresh {
		snapRow, err := h.seoRepo.FindVendorContentToolkitSnapshot(kind, kw, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
			var cached contenttoolkit.ToolkitVendor
			if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
				if cached.Seed == "" {
					cached.Seed = kw
				}
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[content] snapshot read: %v", err)
		}
	}
	if !h.dataForSEOReady() {
		return contenttoolkit.ToolkitVendor{Seed: kw}, false, services.ErrDataForSEONotConfigured
	}
	out := contenttoolkit.ToolkitVendor{Seed: kw, Related: []services.RelatedKeyword{}, Items: []services.SERPItem{}}
	related, err := h.dataForSEOSvc.RelatedKeywords(ctx, kw)
	if err != nil {
		out.RelatedError = err.Error()
	} else {
		out.RelatedOK = related.RelatedOK
		out.Related = related.Related
		if limit > 0 && len(out.Related) > limit {
			out.Related = out.Related[:limit]
		}
		if related.RelatedError != "" {
			out.RelatedError = related.RelatedError
		}
	}
	serp, serr := h.dataForSEOSvc.ContentIdeasSERP(ctx, kw, "desktop", 10)
	if serr != nil {
		out.SERPError = serr.Error()
	} else {
		out.SERPOK = serp.OK
		out.Items = serp.Items
		if serp.Error != "" {
			out.SERPError = serp.Error
		}
	}
	now := time.Now().UTC()
	out.FetchedAt = now.Format(time.RFC3339)
	if h.seoRepo != nil {
		raw, _ := json.Marshal(out)
		_ = h.seoRepo.SaveVendorContentToolkitSnapshot(&models.VendorContentToolkitSnapshot{
			Kind:         kind,
			Keyword:      kw,
			LocationCode: services.DataForSEOLocation,
			LanguageCode: services.DataForSEOLanguage,
			Source:       "dataforseo",
			Payload:      string(raw),
			FetchedAt:    now,
		})
	}
	return out, false, nil
}

type contentArticleRequest struct {
	ProjectID uint   `json:"project_id" binding:"required"`
	Keyword   string `json:"keyword"`
	Title     string `json:"title"`
	Tone      string `json:"tone"`
}

// ContentAIArticle writes a standard LLM draft. Not Semrush SEO-boosted.
func (h *SEOHandler) ContentAIArticle(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req contentArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	used, remaining, llmUsed, llmRemaining := h.contentToolkitUsage(userID, limits)
	seed := strings.ToLower(strings.TrimSpace(req.Keyword))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(req.Title))
	}
	if seed == "" {
		utils.BadRequest(c, "keyword or title is required", "MISSING_KEYWORD")
		return
	}
	if h.openai == nil {
		utils.Success(c, gin.H{
			"limits":        limits,
			"used":          used,
			"remaining":     remaining,
			"llm_used":      llmUsed,
			"llm_remaining": llmRemaining,
			"available":     false,
			"locked":        true,
			"keyword":       seed,
			"message":       "No LLM key is configured. This is not Semrush's SEO-boosted generator.",
			"honesty":       "Drafts use the configured OpenAI-compatible LLM. SEO-boosted articles, Brand Voice, and AI images stay Not implemented.",
		}, nil)
		return
	}
	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Content Toolkit limit reached (%d on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if llmUsed >= limits.LLMDraftsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily LLM draft limit reached (%d on %s).", limits.LLMDraftsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertContentToolkitRequest(userID, "article", seed)
		used++
		llmUsed++
		remaining = limits.RequestsPerDay - used
		llmRemaining = limits.LLMDraftsPerDay - llmUsed
		if remaining < 0 {
			remaining = 0
		}
		if llmRemaining < 0 {
			llmRemaining = 0
		}
	}
	titles := []string{}
	if cached, ok := h.cachedContentToolkit("topic_finder", seed); ok {
		for _, it := range cached.Items {
			if strings.TrimSpace(it.Title) != "" {
				titles = append(titles, it.Title)
			}
		}
	}
	instruction := "Write a long-form informational article for United States searchers. Use clear H2 headings. Do not invent statistics, rankings, or citations. If rival titles are listed, treat them as SERP context only."
	prompt := "Topic: " + seed
	if req.Title != "" {
		prompt += "\nWorking title: " + req.Title
	}
	if req.Tone != "" {
		prompt += "\nTone: " + req.Tone
	}
	if len(titles) > 0 {
		prompt += "\nSERP titles (context, not to copy):\n- " + strings.Join(titles, "\n- ")
	}
	body, err := h.openai.RewriteText(c.Request.Context(), prompt, instruction, 800)
	if err != nil {
		utils.Success(c, gin.H{
			"limits":        limits,
			"used":          used,
			"remaining":     remaining,
			"llm_used":      llmUsed,
			"llm_remaining": llmRemaining,
			"available":     false,
			"keyword":       seed,
			"message":       err.Error(),
			"honesty":       "The LLM call failed. Empty stays —.",
		}, nil)
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = seed
	}
	draft := models.ContentToolkitDraft{
		UserID:    userID,
		ProjectID: project.ID,
		Kind:      "article",
		Title:     title,
		Body:      body,
		Keyword:   seed,
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.SaveContentToolkitDraft(&draft)
	}
	utils.Success(c, gin.H{
		"limits":        limits,
		"used":          used,
		"remaining":     remaining,
		"llm_used":      llmUsed,
		"llm_remaining": llmRemaining,
		"available":     strings.TrimSpace(body) != "",
		"keyword":       seed,
		"draft":         draftJSON(draft),
		"honesty":       "This is a standard LLM draft from the configured key, not a Semrush SEO-boosted article. No Content Score is attached.",
	}, nil)
}

type contentOptimizeRequest struct {
	ProjectID uint     `json:"project_id" binding:"required"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Keywords  []string `json:"keywords"`
	URL       string   `json:"url"`
}

// ContentOptimizer grades pasted text. Content Score stays Not implemented.
func (h *SEOHandler) ContentOptimizer(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req contentOptimizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	used, remaining, _, _ := h.contentToolkitUsage(userID, limits)
	if strings.TrimSpace(req.URL) != "" && strings.TrimSpace(req.Body) == "" {
		utils.Success(c, gin.H{
			"limits":    limits,
			"used":      used,
			"remaining": remaining,
			"available": false,
			"message":   "URL import stays Not implemented. Paste the article text.",
			"reports":   contenttoolkit.BuildOptimizer("", "", nil),
			"honesty":   contenttoolkit.OptimizerHonesty(),
		}, nil)
		return
	}
	if strings.TrimSpace(req.Body) == "" && strings.TrimSpace(req.Title) == "" {
		utils.Success(c, gin.H{
			"limits":    limits,
			"used":      used,
			"remaining": remaining,
			"available": false,
			"message":   "Paste an article to check. Opening this page does not spend a request.",
			"reports":   contenttoolkit.BuildOptimizer("", "", nil),
			"honesty":   contenttoolkit.OptimizerHonesty(),
		}, nil)
		return
	}
	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Content Toolkit limit reached (%d on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertContentToolkitRequest(userID, "optimizer", strings.TrimSpace(req.Title))
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}
	reports := contenttoolkit.BuildOptimizer(req.Title, req.Body, req.Keywords)
	utils.Success(c, gin.H{
		"limits":    limits,
		"used":      used,
		"remaining": remaining,
		"available": true,
		"reports":   reports,
		"honesty":   reports.Honesty,
	}, nil)
}

type contentRepurposeRequest struct {
	ProjectID uint   `json:"project_id" binding:"required"`
	Body      string `json:"body"`
	Format    string `json:"format"`
	URL       string `json:"url"`
}

// ContentRepurpose rewrites pasted text into a social/email draft.
func (h *SEOHandler) ContentRepurpose(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req contentRepurposeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	limits := h.contentToolkitLimits(userID, ptIsAdmin(c))
	used, remaining, llmUsed, llmRemaining := h.contentToolkitUsage(userID, limits)
	format := strings.ToLower(strings.TrimSpace(req.Format))
	switch format {
	case "linkedin", "facebook", "instagram", "x", "pinterest", "email", "gbp":
	default:
		format = "linkedin"
	}
	if strings.TrimSpace(req.URL) != "" && strings.TrimSpace(req.Body) == "" {
		utils.Success(c, gin.H{
			"limits":        limits,
			"used":          used,
			"remaining":     remaining,
			"llm_used":      llmUsed,
			"llm_remaining": llmRemaining,
			"available":     false,
			"message":       "URL import stays Not implemented. Paste the article text.",
			"format":        format,
			"honesty":       "Mailchimp, WordPress, and Google Business Profile publish stay Not implemented. Open Social Poster to schedule a draft.",
		}, nil)
		return
	}
	if strings.TrimSpace(req.Body) == "" {
		utils.BadRequest(c, "body is required", "MISSING_BODY")
		return
	}
	if h.openai == nil {
		utils.Success(c, gin.H{
			"limits":        limits,
			"used":          used,
			"remaining":     remaining,
			"llm_used":      llmUsed,
			"llm_remaining": llmRemaining,
			"available":     false,
			"locked":        true,
			"format":        format,
			"message":       "No LLM key is configured.",
			"honesty":       "Repurpose needs a configured LLM. Mailchimp and WordPress stay Not implemented.",
		}, nil)
		return
	}
	if used >= limits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Content Toolkit limit reached (%d on %s).", limits.RequestsPerDay, limits.PlanLabel))
		return
	}
	if llmUsed >= limits.LLMDraftsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily LLM draft limit reached (%d on %s).", limits.LLMDraftsPerDay, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertContentToolkitRequest(userID, "repurpose", format)
		used++
		llmUsed++
		remaining = limits.RequestsPerDay - used
		llmRemaining = limits.LLMDraftsPerDay - llmUsed
		if remaining < 0 {
			remaining = 0
		}
		if llmRemaining < 0 {
			llmRemaining = 0
		}
	}
	instruction := "Rewrite the article as a single " + format + " post. Do not invent metrics. Keep it under 280 characters for x, otherwise under 500 words."
	body, err := h.openai.RewriteText(c.Request.Context(), req.Body, instruction, 400)
	if err != nil {
		utils.Success(c, gin.H{
			"limits":        limits,
			"used":          used,
			"remaining":     remaining,
			"llm_used":      llmUsed,
			"llm_remaining": llmRemaining,
			"available":     false,
			"format":        format,
			"message":       err.Error(),
		}, nil)
		return
	}
	draft := models.ContentToolkitDraft{
		UserID:    userID,
		ProjectID: project.ID,
		Kind:      "repurpose",
		Title:     format,
		Body:      body,
		Format:    format,
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.SaveContentToolkitDraft(&draft)
	}
	utils.Success(c, gin.H{
		"limits":        limits,
		"used":          used,
		"remaining":     remaining,
		"llm_used":      llmUsed,
		"llm_remaining": llmRemaining,
		"available":     strings.TrimSpace(body) != "",
		"format":        format,
		"draft":         draftJSON(draft),
		"poster_href":   "/social/poster",
		"honesty":       "This is an LLM rewrite of the pasted text. Mailchimp, WordPress, and GBP publish stay Not implemented. Open Social Poster to schedule.",
	}, nil)
}
