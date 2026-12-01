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

// ContentTemplate is the Semrush-style SEO Content Template report.
// GET is cache-only unless fetch=1 or refresh=1. A billed create is one
// lifetime template plus SEO Ideas units (one per keyword) even on a cache hit.
func (h *SEOHandler) ContentTemplate(c *gin.Context) {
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

	_, limits, _ := h.contentIdeasPlan(userID, ptIsAdmin(c))
	usedTemplates := 0
	usedUnits := 0
	if h.seoRepo != nil {
		usedTemplates, _ = h.seoRepo.CountContentTemplateRequests(userID)
		usedUnits, _ = h.seoRepo.SumContentTemplateUnits(userID, startOfUTCMonth())
	}
	remainingTemplates := limits.TemplatesLifetime - usedTemplates
	if limits.Unlimited {
		remainingTemplates = -1
	} else if remainingTemplates < 0 {
		remainingTemplates = 0
	}
	remainingUnits := limits.SEOIdeasPerMonth - usedUnits
	if remainingUnits < 0 {
		remainingUnits = 0
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")
	rawKWs := c.Query("keywords")
	if rawKWs == "" {
		rawKWs = c.Query("keyword")
	}
	device := strings.ToLower(strings.TrimSpace(c.Query("device")))
	if device != "mobile" {
		device = "desktop"
	}
	keywords := parseTemplateKeywords(rawKWs, limits.KeywordsPerTemplate)
	units := len(keywords)
	if units < 1 && rawKWs != "" {
		units = 1
	}

	saved := []models.SEOContentTemplate{}
	if h.seoRepo != nil {
		saved, _ = h.seoRepo.ListSEOContentTemplates(userID, pid)
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":              limits,
			"used_templates":      usedTemplates,
			"remaining_templates": remainingTemplates,
			"used_units":          usedUnits,
			"remaining_units":     remainingUnits,
			"available":           false,
			"configured":          configured,
			"keywords":            keywords,
			"device":              device,
			"source":              "dataforseo",
			"cached":              false,
			"message":             message,
			"saved":               savedTemplatesJSON(saved),
			"reports":             contentideas.BuildTemplateReports(contentideas.TemplateVendor{Keywords: keywords, Device: device}, false),
		}, nil)
	}

	if len(keywords) == 0 {
		emptyPayload(h.dataForSEOReady(), "Enter target keywords and click Create.")
		return
	}
	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}

	key := templateKeywordKey(keywords)
	if !wantFetch {
		result, ok := h.cachedContentTemplate(key, device)
		if ok {
			utils.Success(c, templateJSON(limits, usedTemplates, remainingTemplates, usedUnits, remainingUnits, result, true, saved, "Cached DataForSEO snapshot. Click Create to use a lifetime template and SEO Ideas units."), nil)
			return
		}
		emptyPayload(true, "Click Create to query DataForSEO. This uses vendor credits, one lifetime template, and one SEO Ideas unit per keyword; results cache 24 hours.")
		return
	}

	if !limits.Unlimited && usedTemplates >= limits.TemplatesLifetime {
		utils.Forbidden(c, fmt.Sprintf("SEO Content Template lifetime limit reached (%d templates on %s).", limits.TemplatesLifetime, limits.PlanLabel))
		return
	}
	if usedUnits+units > limits.SEOIdeasPerMonth {
		utils.Forbidden(c, fmt.Sprintf("Monthly SEO Ideas unit limit reached (%d units on %s).", limits.SEOIdeasPerMonth, limits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertContentTemplateRequest(userID, strings.Join(keywords, ","), units)
		usedTemplates++
		usedUnits += units
		remainingTemplates = limits.TemplatesLifetime - usedTemplates
		if limits.Unlimited {
			remainingTemplates = -1
		} else if remainingTemplates < 0 {
			remainingTemplates = 0
		}
		remainingUnits = limits.SEOIdeasPerMonth - usedUnits
		if remainingUnits < 0 {
			remainingUnits = 0
		}
	}

	result, cached, err := h.loadContentTemplate(c.Request.Context(), keywords, device, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":              limits,
			"used_templates":      usedTemplates,
			"remaining_templates": remainingTemplates,
			"used_units":          usedUnits,
			"remaining_units":     remainingUnits,
			"available":           false,
			"configured":          true,
			"keywords":            keywords,
			"device":              device,
			"source":              "dataforseo",
			"cached":              false,
			"message":             msg,
			"saved":               savedTemplatesJSON(saved),
			"reports":             contentideas.BuildTemplateReports(contentideas.TemplateVendor{Keywords: keywords, Device: device}, false),
		}, nil)
		return
	}
	msg := "Google organic top 10 for the first keyword (United States) plus Labs related keywords. Word count and Flesch come from pages we fetched. Referring domains stay Not implemented."
	if cached {
		msg = "Served from 24h cache. Lifetime template and SEO Ideas units still counted because you created."
	}
	utils.Success(c, templateJSON(limits, usedTemplates, remainingTemplates, usedUnits, remainingUnits, result, cached, saved, msg), nil)
}

// SaveContentTemplate stores the current vendor snapshot as a reusable brief.
func (h *SEOHandler) SaveContentTemplate(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req struct {
		ProjectID uint   `json:"project_id"`
		Keywords  string `json:"keywords"`
		Device    string `json:"device"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProjectID == 0 {
		utils.BadRequest(c, "project_id is required", "VALIDATION_ERROR")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	_, limits, _ := h.contentIdeasPlan(userID, ptIsAdmin(c))
	kws := parseTemplateKeywords(req.Keywords, limits.KeywordsPerTemplate)
	if len(kws) == 0 {
		utils.BadRequest(c, "keywords are required", "MISSING_KEYWORDS")
		return
	}
	device := strings.ToLower(strings.TrimSpace(req.Device))
	if device != "mobile" {
		device = "desktop"
	}
	result, ok := h.cachedContentTemplate(templateKeywordKey(kws), device)
	if !ok {
		utils.BadRequest(c, "Create a template first so there is a snapshot to save.", "NO_SNAPSHOT")
		return
	}
	raw, _ := json.Marshal(result)
	row := &models.SEOContentTemplate{
		UserID:    userID,
		ProjectID: req.ProjectID,
		Keywords:  strings.Join(kws, ","),
		Device:    device,
		Payload:   string(raw),
	}
	if h.seoRepo != nil {
		if err := h.seoRepo.SaveSEOContentTemplate(row); err != nil {
			utils.InternalError(c, "Could not save template")
			return
		}
	}
	saved := []models.SEOContentTemplate{}
	if h.seoRepo != nil {
		saved, _ = h.seoRepo.ListSEOContentTemplates(userID, req.ProjectID)
	}
	utils.Success(c, gin.H{
		"id":      row.ID,
		"saved":   savedTemplatesJSON(saved),
		"message": "Template saved for SEO Writing Assistant.",
	}, nil)
}

func templateJSON(limits contentideas.TemplateLimits, usedT, remT, usedU, remU int, result contentideas.TemplateVendor, cached bool, saved []models.SEOContentTemplate, message string) gin.H {
	return gin.H{
		"limits":              limits,
		"used_templates":      usedT,
		"remaining_templates": remT,
		"used_units":          usedU,
		"remaining_units":     remU,
		"available":           result.HasAnyData(),
		"configured":          true,
		"source":              "dataforseo",
		"keywords":            result.Keywords,
		"device":              result.Device,
		"cached":              cached,
		"fetched_at":          result.FetchedAt,
		"message":             message,
		"saved":               savedTemplatesJSON(saved),
		"reports":             contentideas.BuildTemplateReports(result, result.HasAnyData()),
	}
}

func savedTemplatesJSON(rows []models.SEOContentTemplate) []gin.H {
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":         r.ID,
			"keywords":   r.Keywords,
			"device":     r.Device,
			"created_at": r.CreatedAt,
		})
	}
	return out
}

func (h *SEOHandler) cachedContentTemplate(keywordKey, device string) (contentideas.TemplateVendor, bool) {
	if keywordKey == "" || h.seoRepo == nil {
		return contentideas.TemplateVendor{}, false
	}
	snap, err := h.seoRepo.FindVendorContentTemplateSnapshot(keywordKey, device, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return contentideas.TemplateVendor{}, false
	}
	var cached contentideas.TemplateVendor
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil {
		return contentideas.TemplateVendor{}, false
	}
	return cached, true
}

func (h *SEOHandler) loadContentTemplate(ctx context.Context, keywords []string, device string, refresh bool) (contentideas.TemplateVendor, bool, error) {
	if len(keywords) == 0 {
		return contentideas.TemplateVendor{}, false, fmt.Errorf("invalid keywords")
	}
	key := templateKeywordKey(keywords)
	if h.seoRepo != nil && !refresh {
		snapRow, err := h.seoRepo.FindVendorContentTemplateSnapshot(key, device, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snapRow != nil && time.Since(snapRow.FetchedAt) < vendorSnapshotTTL && snapRow.Payload != "" {
			var cached contentideas.TemplateVendor
			if json.Unmarshal([]byte(snapRow.Payload), &cached) == nil {
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] content template snapshot read: %v", err)
		}
	}
	if !h.dataForSEOReady() {
		return contentideas.TemplateVendor{Keywords: keywords, Device: device}, false, services.ErrDataForSEONotConfigured
	}

	out := contentideas.TemplateVendor{Keywords: keywords, Device: device, Overview: map[string]services.KeywordLabsMetrics{}}
	primary := keywords[0]
	serp, err := h.dataForSEOSvc.ContentIdeasSERP(ctx, primary, device, 10)
	if err != nil {
		return out, false, err
	}
	if serp.OK {
		out.RivalsOK = true
		out.Rivals = rivalsFromSERP(serp)
		for i := range out.Rivals {
			contentideas.FetchRival(ctx, &out.Rivals[i])
		}
	}
	related, rerr := h.dataForSEOSvc.RelatedKeywords(ctx, primary)
	if rerr == nil && related.RelatedOK {
		out.RelatedOK = true
		out.Related = relatedToMagic(related)
	}
	if overview, oerr := h.dataForSEOSvc.KeywordOverview(ctx, keywords); oerr == nil {
		out.Overview = overview
	}

	now := time.Now().UTC()
	out.FetchedAt = now.Format(time.RFC3339)
	if h.seoRepo != nil {
		raw, _ := json.Marshal(out)
		_ = h.seoRepo.SaveVendorContentTemplateSnapshot(&models.VendorContentTemplateSnapshot{
			KeywordKey:   key,
			Device:       device,
			LocationCode: services.DataForSEOLocation,
			LanguageCode: services.DataForSEOLanguage,
			Source:       "dataforseo",
			Payload:      string(raw),
			FetchedAt:    now,
		})
	}
	return out, false, nil
}

func parseTemplateKeywords(raw string, capN int) []string {
	raw = strings.NewReplacer("\n", ",", "\r", ",", ";", ",", "\t", ",").Replace(raw)
	seen := map[string]bool{}
	out := []string{}
	for _, p := range strings.Split(raw, ",") {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
		if capN > 0 && len(out) >= capN {
			break
		}
	}
	return out
}

func templateKeywordKey(keywords []string) string {
	joined := strings.Join(keywords, ",")
	if len(joined) <= 255 {
		return joined
	}
	return joined[:255]
}

func rivalsFromSERP(res services.SERPKeywordResult) []contentideas.RivalPage {
	out := []contentideas.RivalPage{}
	for _, it := range res.Items {
		if strings.TrimSpace(it.URL) == "" && strings.TrimSpace(it.Title) == "" {
			continue
		}
		pos := it.RankGroup
		if pos == 0 {
			pos = it.RankAbsolute
		}
		out = append(out, contentideas.RivalPage{
			Position:    pos,
			Title:       it.Title,
			URL:         it.URL,
			Domain:      it.Domain,
			Description: it.Description,
		})
		if len(out) >= 10 {
			break
		}
	}
	return out
}

func relatedToMagic(res services.RelatedKeywordsResult) []services.MagicKeyword {
	out := []services.MagicKeyword{}
	for _, r := range res.Related {
		kw := strings.ToLower(strings.TrimSpace(r.Keyword))
		if kw == "" {
			continue
		}
		out = append(out, services.MagicKeyword{
			Keyword:      kw,
			SearchVolume: r.SearchVolume,
			KD:           r.KD,
			CPC:          r.CPC,
			Source:       "related",
		})
	}
	return out
}
