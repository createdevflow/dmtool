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

	"backend/internal/linkbuilding"
	"backend/internal/models"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *SEOHandler) linkBuildingPlan(userID uint, isAdmin bool) (linkbuilding.AnalyticsLimits, linkbuilding.ReferringLimits, linkbuilding.AuditLimits) {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return linkbuilding.ForPlan(plan, isAdmin)
}

func parseHostList(raw string, max int) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	}) {
		host := services.NormalizeDomain(part)
		if host == "" || seen[host] {
			continue
		}
		seen[host] = true
		out = append(out, host)
		if max > 0 && len(out) >= max {
			break
		}
	}
	return out
}

// Backlinks is the Semrush-style Backlink Analytics report.
// GET is cache-only unless fetch=1 or refresh=1.
func (h *SEOHandler) Backlinks(c *gin.Context) {
	h.backlinkAnalytics(c)
}

func (h *SEOHandler) backlinkAnalytics(c *gin.Context) {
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

	analyticsLimits, _, _ := h.linkBuildingPlan(userID, ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountBacklinkAnalyticsRequests(userID, startOfUTCDay())
	}
	remaining := analyticsLimits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}

	domain := c.Query("domain")
	if domain == "" {
		domain = project.URL
	}
	host := services.NormalizeDomain(domain)
	compare := parseHostList(c.Query("compare"), 4)
	bulk := parseHostList(c.Query("targets"), analyticsLimits.BulkTargets)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     analyticsLimits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    linkbuilding.BuildAnalyticsReports(analyticsLimits, services.BacklinkAnalyticsResult{Domain: host}, false),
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

	cacheKey := host
	if len(bulk) > 0 {
		cacheKey = "bulk:" + strings.Join(bulk, ",")
	}

	if !wantFetch {
		if cached, ok := h.cachedBacklinkAnalytics(cacheKey); ok {
			utils.Success(c, analyticsJSON(analyticsLimits, used, remaining, cached, true, "Cached DataForSEO snapshot. Click Analyze to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Analyze to query DataForSEO. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= analyticsLimits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Backlink Analytics limit reached (%d searches on %s).", analyticsLimits.RequestsPerDay, analyticsLimits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		label := host
		if label == "" {
			label = cacheKey
		}
		_ = h.seoRepo.InsertBacklinkAnalyticsRequest(userID, label)
		used++
		remaining = analyticsLimits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadBacklinkAnalytics(c.Request.Context(), host, analyticsLimits.ResultsPerReport, compare, bulk, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":     analyticsLimits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": true,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    linkbuilding.BuildAnalyticsReports(analyticsLimits, services.BacklinkAnalyticsResult{Domain: host}, false),
		}, nil)
		return
	}
	msg := "DataForSEO Backlinks index. Rank is DataForSEO Rank, not Moz Domain Authority."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, analyticsJSON(analyticsLimits, used, remaining, result, cached, msg), nil)
}

func analyticsJSON(limits linkbuilding.AnalyticsLimits, used, remaining int, result services.BacklinkAnalyticsResult, cached bool, message string) gin.H {
	return gin.H{
		"limits":          limits,
		"used_today":      used,
		"remaining":       remaining,
		"available":       result.HasAnyData(),
		"configured":      true,
		"source":          result.Source,
		"domain":          result.Domain,
		"location_code":   result.LocationCode,
		"location_name":   result.LocationName,
		"language_code":   result.LanguageCode,
		"cached":          cached,
		"fetched_at":      result.FetchedAt.Format(time.RFC3339),
		"message":         message,
		"summary_ok":      result.SummaryOK,
		"summary_error":   result.SummaryError,
		"referring_ok":    result.ReferringOK,
		"referring_error": result.ReferringError,
		"reports":         linkbuilding.BuildAnalyticsReports(limits, result, result.HasAnyData()),
	}
}

func (h *SEOHandler) cachedBacklinkAnalytics(domain string) (services.BacklinkAnalyticsResult, bool) {
	host := domain
	if !strings.HasPrefix(domain, "bulk:") {
		host = services.NormalizeDomain(domain)
	}
	if host == "" || h.seoRepo == nil {
		return services.BacklinkAnalyticsResult{}, false
	}
	snap, err := h.seoRepo.FindVendorBacklinkAnalyticsSnapshot(host, services.DataForSEOLocation, services.DataForSEOLanguage)
	if err != nil || snap == nil || snap.Payload == "" {
		return services.BacklinkAnalyticsResult{}, false
	}
	var cached services.BacklinkAnalyticsResult
	if json.Unmarshal([]byte(snap.Payload), &cached) != nil || !cached.HasAnyData() {
		return services.BacklinkAnalyticsResult{}, false
	}
	cached.Cached = true
	return cached, true
}

func (h *SEOHandler) loadBacklinkAnalytics(ctx context.Context, domain string, limit int, compare, bulk []string, refresh bool) (services.BacklinkAnalyticsResult, bool, error) {
	cacheKey := domain
	if len(bulk) > 0 {
		cacheKey = "bulk:" + strings.Join(bulk, ",")
	} else {
		cacheKey = services.NormalizeDomain(domain)
		if cacheKey == "" {
			return services.BacklinkAnalyticsResult{}, false, fmt.Errorf("invalid domain")
		}
	}
	if h.seoRepo != nil && !refresh {
		snap, err := h.seoRepo.FindVendorBacklinkAnalyticsSnapshot(cacheKey, services.DataForSEOLocation, services.DataForSEOLanguage)
		if err == nil && snap != nil && time.Since(snap.FetchedAt) < vendorSnapshotTTL && snap.Payload != "" {
			var cached services.BacklinkAnalyticsResult
			if json.Unmarshal([]byte(snap.Payload), &cached) == nil && cached.HasAnyData() {
				cached.Cached = true
				return cached, true, nil
			}
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("[seo] backlink analytics snapshot read: %v", err)
		}
	}

	result, err := h.dataForSEOSvc.BacklinkAnalytics(ctx, domain, limit, compare, bulk)
	if err != nil {
		return result, false, err
	}
	if result.Source == "" {
		result.Source = "dataforseo"
	}
	if result.LocationCode == 0 {
		result.LocationCode = services.DataForSEOLocation
	}
	if result.LanguageCode == "" {
		result.LanguageCode = services.DataForSEOLanguage
	}
	if result.FetchedAt.IsZero() {
		result.FetchedAt = time.Now().UTC()
	}
	if h.seoRepo != nil && result.HasAnyData() {
		raw, _ := json.Marshal(result)
		_ = h.seoRepo.SaveVendorBacklinkAnalyticsSnapshot(&models.VendorBacklinkAnalyticsSnapshot{
			Domain:       cacheKey,
			LocationCode: result.LocationCode,
			LanguageCode: result.LanguageCode,
			Source:       result.Source,
			Payload:      string(raw),
			FetchedAt:    result.FetchedAt,
		})
		if len(bulk) == 0 && result.SummaryOK {
			explorer := services.BacklinkExplorerResult{
				Domain:         result.Domain,
				Source:         result.Source,
				LocationCode:   result.LocationCode,
				LocationName:   result.LocationName,
				LanguageCode:   result.LanguageCode,
				Audit:          result.Audit,
				SummaryOK:      result.SummaryOK,
				SummaryError:   result.SummaryError,
				Referring:      result.Referring,
				ReferringOK:    result.ReferringOK,
				ReferringError: result.ReferringError,
				TotalCount:     result.ReferringTotal,
				FetchedAt:      result.FetchedAt,
			}
			if len(explorer.Referring) > 15 {
				explorer.Referring = explorer.Referring[:15]
			}
			eraw, _ := json.Marshal(explorer)
			_ = h.seoRepo.SaveVendorBacklinkExplorerSnapshot(&models.VendorBacklinkExplorerSnapshot{
				Domain:       result.Domain,
				LocationCode: result.LocationCode,
				LanguageCode: result.LanguageCode,
				Source:       result.Source,
				Payload:      string(eraw),
				FetchedAt:    result.FetchedAt,
			})
		}
	}
	return result, false, nil
}

// ReferringDomains is the Semrush-style Referring Domains report.
func (h *SEOHandler) ReferringDomains(c *gin.Context) {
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

	_, referringLimits, _ := h.linkBuildingPlan(userID, ptIsAdmin(c))
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountReferringDomainsRequests(userID, startOfUTCDay())
	}
	remaining := referringLimits.RequestsPerDay - used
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
			"limits":     referringLimits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": configured,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    linkbuilding.BuildReferringReports(referringLimits, services.BacklinkAnalyticsResult{Domain: host}, false),
		}, nil)
	}

	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if host == "" {
		emptyPayload(true, "Enter a domain and click Analyze.")
		return
	}

	if !wantFetch {
		if cached, ok := h.cachedBacklinkAnalytics(host); ok {
			utils.Success(c, referringJSON(referringLimits, used, remaining, cached, true, "Cached DataForSEO snapshot. Click Analyze to use a daily request."), nil)
			return
		}
		emptyPayload(true, "Click Analyze to query DataForSEO referring domains. This uses vendor credits and one daily request; results cache 24 hours.")
		return
	}

	if used >= referringLimits.RequestsPerDay {
		utils.Forbidden(c, fmt.Sprintf("Daily Referring Domains limit reached (%d searches on %s).", referringLimits.RequestsPerDay, referringLimits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertReferringDomainsRequest(userID, host)
		used++
		remaining = referringLimits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	result, cached, err := h.loadBacklinkAnalytics(c.Request.Context(), host, referringLimits.ResultsPerReport, nil, nil, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":     referringLimits,
			"used_today": used,
			"remaining":  remaining,
			"available":  false,
			"configured": true,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    linkbuilding.BuildReferringReports(referringLimits, services.BacklinkAnalyticsResult{Domain: host}, false),
		}, nil)
		return
	}
	msg := "DataForSEO referring domains. Rank is DataForSEO Rank, not Semrush Authority Score."
	if cached {
		msg = "Served from 24h cache. Daily request still counted because you searched."
	}
	utils.Success(c, referringJSON(referringLimits, used, remaining, result, cached, msg), nil)
}

func referringJSON(limits linkbuilding.ReferringLimits, used, remaining int, result services.BacklinkAnalyticsResult, cached bool, message string) gin.H {
	return gin.H{
		"limits":          limits,
		"used_today":      used,
		"remaining":       remaining,
		"available":       result.HasAnyData(),
		"configured":      true,
		"source":          result.Source,
		"domain":          result.Domain,
		"cached":          cached,
		"fetched_at":      result.FetchedAt.Format(time.RFC3339),
		"message":         message,
		"referring_ok":    result.ReferringOK,
		"referring_error": result.ReferringError,
		"reports":         linkbuilding.BuildReferringReports(limits, result, result.HasAnyData()),
	}
}

// BacklinkAudit is the Semrush-style Backlink Audit campaign.
func (h *SEOHandler) BacklinkAudit(c *gin.Context) {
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

	_, _, auditLimits := h.linkBuildingPlan(userID, ptIsAdmin(c))
	since := time.Now().UTC().AddDate(0, 0, -7)
	used := 0
	if h.seoRepo != nil {
		used, _ = h.seoRepo.CountBacklinkAuditRequests(userID, since)
	}

	domain := c.Query("domain")
	if domain == "" {
		domain = project.URL
	}
	host := services.NormalizeDomain(domain)
	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	var campaign *models.BacklinkAuditCampaign
	if h.seoRepo != nil && host != "" {
		if row, err := h.seoRepo.FindBacklinkAuditCampaign(pid, host); err == nil {
			campaign = row
		}
	}
	items := []models.BacklinkAuditItem{}
	if h.seoRepo != nil && host != "" {
		if rows, err := h.seoRepo.ListBacklinkAuditItems(userID, pid, host); err == nil {
			items = rows
		}
	}

	emptyPayload := func(configured bool, message string) {
		utils.Success(c, gin.H{
			"limits":     auditLimits,
			"used_week":  used,
			"available":  false,
			"configured": configured,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    message,
			"reports":    linkbuilding.BuildAuditReports(auditLimits, services.BacklinkAnalyticsResult{Domain: host}, campaign, items, false),
		}, nil)
	}

	if !h.dataForSEOReady() {
		emptyPayload(false, "DataForSEO is not connected. Set DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD.")
		return
	}
	if host == "" {
		emptyPayload(true, "Enter a domain and click Run audit.")
		return
	}

	if !wantFetch {
		if cached, ok := h.cachedBacklinkAnalytics(host); ok {
			utils.Success(c, auditJSON(auditLimits, used, cached, campaign, items, true, "Cached DataForSEO snapshot. Click Run audit to use a re-run."), nil)
			return
		}
		emptyPayload(true, "Click Run audit to query DataForSEO. Free can re-run once per week. Results cache 24 hours.")
		return
	}

	if !auditLimits.UnlimitedRun && used >= 1 {
		utils.Forbidden(c, fmt.Sprintf("Backlink Audit re-run limit reached (once per %d days on %s).", auditLimits.RerunDays, auditLimits.PlanLabel))
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertBacklinkAuditRequest(userID, pid, host)
		used++
	}

	analyticsLimits, _, _ := h.linkBuildingPlan(userID, ptIsAdmin(c))
	result, cached, err := h.loadBacklinkAnalytics(c.Request.Context(), host, analyticsLimits.ResultsPerReport, nil, nil, refresh)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not connected") {
			emptyPayload(false, "DataForSEO is not connected.")
			return
		}
		utils.Success(c, gin.H{
			"limits":     auditLimits,
			"used_week":  used,
			"available":  false,
			"configured": true,
			"domain":     host,
			"source":     "dataforseo",
			"cached":     false,
			"message":    msg,
			"reports":    linkbuilding.BuildAuditReports(auditLimits, services.BacklinkAnalyticsResult{Domain: host}, campaign, items, false),
		}, nil)
		return
	}
	msg := "DataForSEO backlink index for this campaign. Toxicity Score is Not implemented. Lists are local and not sent to Google."
	if cached {
		msg = "Served from 24h cache. Re-run still counted because you searched."
	}
	utils.Success(c, auditJSON(auditLimits, used, result, campaign, items, cached, msg), nil)
}

func auditJSON(limits linkbuilding.AuditLimits, used int, result services.BacklinkAnalyticsResult, campaign *models.BacklinkAuditCampaign, items []models.BacklinkAuditItem, cached bool, message string) gin.H {
	return gin.H{
		"limits":     limits,
		"used_week":  used,
		"available":  result.HasAnyData(),
		"configured": true,
		"source":     result.Source,
		"domain":     result.Domain,
		"cached":     cached,
		"fetched_at": result.FetchedAt.Format(time.RFC3339),
		"message":    message,
		"reports":    linkbuilding.BuildAuditReports(limits, result, campaign, items, result.HasAnyData()),
	}
}

type auditCampaignBody struct {
	ProjectID  uint   `json:"project_id"`
	Domain     string `json:"domain"`
	Scope      string `json:"scope"`
	BrandName  string `json:"brand_name"`
	Categories string `json:"categories"`
	Countries  string `json:"countries"`
}

// SaveBacklinkAuditCampaign stores local audit setup (not a vendor call).
func (h *SEOHandler) SaveBacklinkAuditCampaign(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var body auditCampaignBody
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.BadRequest(c, "invalid body", "INVALID_BODY")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(body.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	host := services.NormalizeDomain(body.Domain)
	if host == "" {
		host = services.NormalizeDomain(project.URL)
	}
	if host == "" {
		utils.BadRequest(c, "domain is required", "MISSING_DOMAIN")
		return
	}
	scope := strings.TrimSpace(body.Scope)
	if scope == "" {
		scope = "root"
	}
	row := &models.BacklinkAuditCampaign{
		UserID:     userID,
		ProjectID:  body.ProjectID,
		Domain:     host,
		Scope:      scope,
		BrandName:  strings.TrimSpace(body.BrandName),
		Categories: strings.TrimSpace(body.Categories),
		Countries:  strings.TrimSpace(body.Countries),
	}
	if h.seoRepo == nil {
		utils.InternalError(c, "storage unavailable")
		return
	}
	if err := h.seoRepo.SaveBacklinkAuditCampaign(row); err != nil {
		utils.InternalError(c, "could not save campaign")
		return
	}
	saved, _ := h.seoRepo.FindBacklinkAuditCampaign(body.ProjectID, host)
	utils.Success(c, gin.H{"campaign": saved}, nil)
}

type auditItemBody struct {
	ProjectID uint   `json:"project_id"`
	Domain    string `json:"domain"`
	Kind      string `json:"kind"`
	Scope     string `json:"scope"`
	Target    string `json:"target"`
	SourceURL string `json:"source_url"`
	Anchor    string `json:"anchor"`
	ID        uint   `json:"id"`
}

// SaveBacklinkAuditItem moves a URL/domain into whitelist, remove, or disavow.
func (h *SEOHandler) SaveBacklinkAuditItem(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var body auditItemBody
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.BadRequest(c, "invalid body", "INVALID_BODY")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(body.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	kind := strings.ToLower(strings.TrimSpace(body.Kind))
	if kind != "whitelist" && kind != "remove" && kind != "disavow" {
		utils.BadRequest(c, "kind must be whitelist, remove, or disavow", "INVALID_KIND")
		return
	}
	scope := strings.ToLower(strings.TrimSpace(body.Scope))
	if scope != "url" && scope != "domain" {
		scope = "url"
	}
	target := strings.TrimSpace(body.Target)
	if target == "" {
		utils.BadRequest(c, "target is required", "MISSING_TARGET")
		return
	}
	host := services.NormalizeDomain(body.Domain)
	if host == "" {
		host = services.NormalizeDomain(project.URL)
	}
	row := &models.BacklinkAuditItem{
		UserID:    userID,
		ProjectID: body.ProjectID,
		Domain:    host,
		Kind:      kind,
		Scope:     scope,
		Target:    target,
		SourceURL: strings.TrimSpace(body.SourceURL),
		Anchor:    strings.TrimSpace(body.Anchor),
	}
	if h.seoRepo == nil {
		utils.InternalError(c, "storage unavailable")
		return
	}
	if err := h.seoRepo.SaveBacklinkAuditItem(row); err != nil {
		utils.InternalError(c, "could not save item")
		return
	}
	items, _ := h.seoRepo.ListBacklinkAuditItems(userID, body.ProjectID, host)
	utils.Success(c, gin.H{"items": items, "item": row}, nil)
}

// DeleteBacklinkAuditItem removes a local audit list row.
func (h *SEOHandler) DeleteBacklinkAuditItem(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if id == 0 {
		utils.BadRequest(c, "id is required", "MISSING_ID")
		return
	}
	if h.seoRepo == nil {
		utils.InternalError(c, "storage unavailable")
		return
	}
	if err := h.seoRepo.DeleteBacklinkAuditItem(uint(id), userID); err != nil {
		utils.InternalError(c, "could not delete item")
		return
	}
	utils.Success(c, gin.H{"deleted": true}, nil)
}

// BacklinkAuditDisavowTXT writes a local disavow file. It is not uploaded to Google.
func (h *SEOHandler) BacklinkAuditDisavowTXT(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	project, err := h.projectRepo.FindByIDAndUser(uint(projectID), userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	host := services.NormalizeDomain(c.Query("domain"))
	if host == "" {
		host = services.NormalizeDomain(project.URL)
	}
	items := []models.BacklinkAuditItem{}
	if h.seoRepo != nil {
		if rows, err := h.seoRepo.ListBacklinkAuditItems(userID, uint(projectID), host); err == nil {
			items = rows
		}
	}
	var b strings.Builder
	b.WriteString("# This DMTool disavow list is local. It is not uploaded to Google.\n")
	b.WriteString("# Rank is DataForSEO Rank. Toxicity Score is not implemented.\n")
	n := 0
	for _, it := range items {
		if it.Kind != "disavow" {
			continue
		}
		n++
		if it.Scope == "domain" {
			b.WriteString("domain:" + it.Target + "\n")
		} else {
			b.WriteString(it.Target + "\n")
		}
	}
	if n == 0 {
		b.WriteString("# No disavow rows yet.\n")
	}
	c.Header("Content-Disposition", "attachment; filename=disavow-"+host+".txt")
	c.Data(200, "text/plain; charset=utf-8", []byte(b.String()))
}
