package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"backend/internal/models"
	"backend/internal/socialtoolkit"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const socialTrackerLiveFetchCap = 8

func (h *SocialHandler) toolkitPlan(userID uint, isAdmin bool) socialtoolkit.Limits {
	plan := models.PlanCodeFree
	if h.seoRepo != nil {
		if code, err := h.seoRepo.FindPlanCodeByUser(userID); err == nil && code != "" {
			plan = code
		}
	}
	return socialtoolkit.ForPlan(plan, isAdmin)
}

func (h *SocialHandler) toolkitProject(c *gin.Context) (*models.Project, uint, bool) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		projectIDStr = c.PostForm("project_id")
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

func (h *SocialHandler) liveSocial(projectID uint) []models.SocialMetric {
	if h.metricRepo == nil {
		return nil
	}
	rows, err := h.metricRepo.FindLatestSocialMetrics(projectID)
	if err != nil {
		return nil
	}
	return socialtoolkit.LiveMetrics(rows)
}

func (h *SocialHandler) socialHistory(projectID uint) []models.SocialMetric {
	if h.metricRepo == nil {
		return nil
	}
	rows, err := h.metricRepo.FindSocialMetricsByProject(projectID, 90)
	if err != nil {
		return nil
	}
	return socialtoolkit.LiveMetrics(rows)
}

func (h *SocialHandler) connectedAccounts(userID uint, project *models.Project) []socialtoolkit.AccountRef {
	out := []socialtoolkit.AccountRef{}
	metaOK := h.resolveMetaAccessToken(userID) != ""
	liOK := h.resolveLinkedinAccessToken(userID) != ""
	if handle := strings.TrimSpace(project.IGHandle); handle != "" {
		src := "handle"
		if metaOK {
			src = "oauth"
		}
		out = append(out, socialtoolkit.AccountRef{Platform: "instagram", Handle: handle, Connected: metaOK, Source: src})
	}
	if handle := strings.TrimSpace(project.FBHandle); handle != "" {
		src := "handle"
		if metaOK {
			src = "oauth"
		}
		out = append(out, socialtoolkit.AccountRef{Platform: "facebook", Handle: handle, Connected: metaOK, Source: src})
	}
	if handle := strings.TrimSpace(project.LinkedinHandle); handle != "" {
		src := "handle"
		if liOK {
			src = "oauth"
		}
		out = append(out, socialtoolkit.AccountRef{Platform: "linkedin", Handle: handle, Connected: liOK, Source: src})
	}
	if metaOK && strings.TrimSpace(project.IGHandle) == "" {
		out = append(out, socialtoolkit.AccountRef{Platform: "instagram", Connected: true, Source: "oauth"})
	}
	if liOK && strings.TrimSpace(project.LinkedinHandle) == "" {
		out = append(out, socialtoolkit.AccountRef{Platform: "linkedin", Connected: true, Source: "oauth"})
	}
	return out
}

func (h *SocialHandler) scheduledThisMonth(projectID uint) int {
	if h.toolkitRepo == nil {
		return 0
	}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	next := start.AddDate(0, 1, 0)
	n, _ := h.toolkitRepo.CountScheduledThisMonth(projectID, start, next)
	return n
}

func (h *SocialHandler) SocialDashboard(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	live := h.liveSocial(project.ID)
	hist := h.socialHistory(project.ID)
	accounts := h.connectedAccounts(userID, project)
	scheduled := h.scheduledThisMonth(project.ID)
	reports := socialtoolkit.BuildDashboard(live, hist, accounts, scheduled, limits)
	msg := "Connect Meta or LinkedIn, or set an Instagram handle, then sync social metrics."
	if len(live) > 0 {
		msg = "Live connected-account snapshots for this project. Simulated rows are hidden."
	}
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  len(live) > 0,
		"configured": true,
		"source":     "social_metrics",
		"message":    msg,
		"reports":    reports,
	}, nil)
}

func (h *SocialHandler) SocialPoster(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	tasks := []models.Task{}
	if h.taskRepo != nil {
		if rows, err := h.taskRepo.FindAllByProject(project.ID); err == nil {
			tasks = rows
		}
	}
	used := h.scheduledThisMonth(project.ID)
	reports := socialtoolkit.BuildPoster(tasks, used, limits)
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  len(tasks) > 0,
		"configured": true,
		"source":     "calendar",
		"message":    "Schedule Instagram, Facebook, or LinkedIn posts. Publishing needs Meta or LinkedIn OAuth.",
		"reports":    reports,
	}, nil)
}

type socialPosterBody struct {
	ProjectID   uint   `json:"project_id"`
	Title       string `json:"title"`
	Platform    string `json:"platform"`
	ContentType string `json:"content_type"`
	Caption     string `json:"caption"`
	Tags        string `json:"tags"`
	DueDate     string `json:"due_date"`
}

func (h *SocialHandler) CreateSocialPoster(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req socialPosterBody
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	if req.ProjectID == 0 || strings.TrimSpace(req.Title) == "" {
		utils.BadRequest(c, "project_id and title are required", "MISSING_FIELDS")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	platform := socialtoolkit.NormalizePlatform(req.Platform)
	if platform == "" {
		platform = "instagram"
	}
	if !socialtoolkit.IsPublishPlatform(platform) {
		utils.BadRequest(c, "Publishing on "+platform+" is Not implemented. Use instagram, facebook, or linkedin.", "PLATFORM_NOT_IMPLEMENTED")
		return
	}
	if h.taskRepo == nil {
		utils.InternalError(c, "Calendar is not available")
		return
	}
	used := h.scheduledThisMonth(project.ID)
	if limits.ScheduledPostsMonth >= 0 && used >= limits.ScheduledPostsMonth {
		utils.Forbidden(c, fmt.Sprintf("Monthly scheduled post limit reached (%d on %s).", limits.ScheduledPostsMonth, limits.PlanLabel))
		return
	}
	var due *time.Time
	if strings.TrimSpace(req.DueDate) != "" {
		parsed, perr := time.Parse(time.RFC3339, req.DueDate)
		if perr != nil {
			utils.BadRequest(c, "due_date must be RFC3339", "INVALID_DUE_DATE")
			return
		}
		utc := parsed.UTC()
		due = &utc
	}
	ct := strings.TrimSpace(req.ContentType)
	if ct == "" {
		ct = "post"
	}
	task := &models.Task{
		ProjectID:      project.ID,
		Title:          strings.TrimSpace(req.Title),
		Platform:       platform,
		ContentType:    ct,
		Caption:        req.Caption,
		Tags:           req.Tags,
		Source:         "manual",
		DueDate:        due,
		PublishStatus:  "scheduled",
		PipelineStatus: "draft",
	}
	if err := h.taskRepo.Create(task); err != nil {
		utils.InternalError(c, "Failed to schedule post")
		return
	}
	utils.Success(c, gin.H{
		"id":       task.ID,
		"title":    task.Title,
		"platform": task.Platform,
		"due_date": req.DueDate,
	}, nil)
}

func (h *SocialHandler) SocialTracker(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	used := 0
	if h.toolkitRepo != nil {
		used, _ = h.toolkitRepo.CountTrackerRequests(userID, startOfUTCDay())
	}
	remaining := limits.RequestsPerDay - used
	if remaining < 0 {
		remaining = 0
	}
	profiles := []models.SocialTrackerProfile{}
	if h.toolkitRepo != nil {
		if rows, err := h.toolkitRepo.ListTrackerProfiles(userID, project.ID); err == nil {
			profiles = rows
		}
	}

	refresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	wantFetch := refresh || c.Query("fetch") == "1" || strings.EqualFold(c.Query("fetch"), "true")

	reports := socialtoolkit.EmptyTracker()
	if len(profiles) > limits.CompetitorProfiles && limits.CompetitorProfiles > 0 {
		profiles = profiles[:limits.CompetitorProfiles]
	}

	if wantFetch && h.toolkitRepo != nil {
		if used >= limits.RequestsPerDay {
			utils.Forbidden(c, fmt.Sprintf("Daily Social Tracker limit reached (%d on %s).", limits.RequestsPerDay, limits.PlanLabel))
			return
		}
		_ = h.toolkitRepo.InsertTrackerRequest(userID, "analyze", "instagram")
		used++
		remaining = limits.RequestsPerDay - used
		if remaining < 0 {
			remaining = 0
		}
	}

	liveLeft := socialTrackerLiveFetchCap
	rows := make([]socialtoolkit.TrackerRow, 0, len(profiles))
	anyOK := false
	for _, p := range profiles {
		platform := socialtoolkit.NormalizePlatform(p.Platform)
		handle := socialtoolkit.NormalizeHandle(p.Handle)
		var snap *socialtoolkit.TrackerSnapshot
		cached := false
		if h.toolkitRepo != nil {
			if stored, err := h.toolkitRepo.FindTrackerSnapshot(platform, handle); err == nil && stored != nil && stored.Payload != "" {
				fresh := time.Since(stored.FetchedAt) < vendorSnapshotTTL
				if fresh || !wantFetch {
					parsed := socialtoolkit.TrackerSnapshot{}
					if json.Unmarshal([]byte(stored.Payload), &parsed) == nil {
						snap = &parsed
						cached = true
					}
				}
			}
		}
		if wantFetch && (snap == nil || refresh) && liveLeft > 0 && platform == "instagram" {
			if live, src, err := h.fetchTrackerLive(userID, project, handle); err == nil && live != nil {
				liveLeft--
				snap = live
				cached = false
				if h.toolkitRepo != nil {
					raw, _ := json.Marshal(live)
					_ = h.toolkitRepo.SaveTrackerSnapshot(&models.VendorSocialTrackerSnapshot{
						Platform:  platform,
						Handle:    handle,
						Source:    src,
						Payload:   string(raw),
						FetchedAt: time.Now().UTC(),
					})
				}
			} else if snap == nil {
				liveLeft--
			}
		}
		row := socialtoolkit.BuildTrackerRow(p.ID, platform, handle, snap, cached)
		if row.OK {
			anyOK = true
		}
		rows = append(rows, row)
	}
	if limits.ResultsPerReport > 0 && len(rows) > limits.ResultsPerReport {
		rows = rows[:limits.ResultsPerReport]
	}
	reports.Rows = rows

	msg := "Add Instagram competitor handles, then Analyze. GET is cache-only unless fetch=1."
	if wantFetch {
		msg = "Analyze counted as one daily request. Live Instagram lookups cache 24 hours. Simulated estimates are discarded."
	} else if anyOK {
		msg = "Cached competitor snapshots. Click Analyze to refresh (uses one daily request)."
	}
	utils.Success(c, gin.H{
		"limits":     limits,
		"used_today": used,
		"remaining":  remaining,
		"available":  anyOK,
		"configured": true,
		"source":     "social_tracker",
		"cached":     !wantFetch,
		"message":    msg,
		"reports":    reports,
	}, nil)
}

type socialTrackerBody struct {
	ProjectID uint   `json:"project_id"`
	Handle    string `json:"handle"`
	Platform  string `json:"platform"`
}

func (h *SocialHandler) AddSocialTracker(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req socialTrackerBody
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	handle := socialtoolkit.NormalizeHandle(req.Handle)
	platform := socialtoolkit.NormalizePlatform(req.Platform)
	if platform == "" {
		platform = "instagram"
	}
	if handle == "" {
		utils.BadRequest(c, "handle is required", "MISSING_HANDLE")
		return
	}
	if platform != "instagram" {
		utils.BadRequest(c, "Only Instagram competitor handles are connected. Other networks stay Not implemented.", "PLATFORM_NOT_IMPLEMENTED")
		return
	}
	if h.toolkitRepo == nil {
		utils.InternalError(c, "Tracker is not available")
		return
	}
	existing, _ := h.toolkitRepo.ListTrackerProfiles(userID, project.ID)
	if limits.CompetitorProfiles > 0 && len(existing) >= limits.CompetitorProfiles {
		utils.Forbidden(c, fmt.Sprintf("Competitor profile limit reached (%d on %s).", limits.CompetitorProfiles, limits.PlanLabel))
		return
	}
	row := &models.SocialTrackerProfile{
		UserID:    userID,
		ProjectID: project.ID,
		Platform:  platform,
		Handle:    handle,
	}
	if err := h.toolkitRepo.SaveTrackerProfile(row); err != nil {
		utils.InternalError(c, "Failed to save competitor")
		return
	}
	utils.Success(c, gin.H{"id": row.ID, "handle": handle, "platform": platform}, nil)
}

func (h *SocialHandler) DeleteSocialTracker(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		utils.BadRequest(c, "Invalid profile ID", "INVALID_ID")
		return
	}
	if h.toolkitRepo == nil {
		utils.InternalError(c, "Tracker is not available")
		return
	}
	if err := h.toolkitRepo.DeleteTrackerProfile(uint(id), userID, project.ID); err != nil {
		utils.InternalError(c, "Failed to remove competitor")
		return
	}
	utils.Success(c, gin.H{"deleted": true}, nil)
}

func (h *SocialHandler) fetchTrackerLive(userID uint, project *models.Project, handle string) (*socialtoolkit.TrackerSnapshot, string, error) {
	token := h.resolveMetaAccessToken(userID)
	if token != "" && h.metaService != nil {
		accounts, err := h.metaService.GetIGUserAccounts(token)
		if err == nil && len(accounts) > 0 {
			targetID, targetToken := resolveTargetAccount(accounts, project.IGHandle)
			if targetID != "" {
				if targetToken == "" {
					targetToken = token
				}
				found, ferr := h.metaService.FetchCompetitorData(targetID, targetToken, []string{handle})
				if ferr == nil && found != nil {
					if raw, ok := found[handle]; ok && raw != nil {
						snap := &socialtoolkit.TrackerSnapshot{
							Platform:  "instagram",
							Handle:    handle,
							Source:    "meta_business_discovery",
							FetchedAt: time.Now().UTC(),
						}
						if n, _ := raw["name"].(string); n != "" {
							snap.Name = n
						}
						if b, _ := raw["biography"].(string); b != "" {
							snap.Bio = b
						}
						if pic, _ := raw["profile_picture_url"].(string); pic != "" {
							snap.ProfilePic = pic
						}
						snap.Followers = anyToInt64(raw["followers"])
						snap.Posts = anyToInt64(raw["posts"])
						if snap.Followers > 0 || snap.Name != "" {
							return snap, snap.Source, nil
						}
					}
				}
			}
		}
	}
	if h.scraperService == nil {
		return nil, "", errors.New("scraper unavailable")
	}
	data, err := h.scraperService.FetchInstagramPublicLive(handle)
	if err != nil || data == nil || data.IsSimulated {
		return nil, "", fmt.Errorf("live instagram lookup failed")
	}
	return &socialtoolkit.TrackerSnapshot{
		Platform:   "instagram",
		Handle:     handle,
		Name:       data.FullName,
		Bio:        data.Bio,
		Followers:  data.Followers,
		Following:  data.Following,
		Posts:      data.PostCount,
		ProfilePic: data.ProfilePic,
		Source:     "instagram_public",
		FetchedAt:  time.Now().UTC(),
	}, "instagram_public", nil
}

func anyToInt64(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	default:
		return 0
	}
}

func (h *SocialHandler) SocialContentInsights(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	live := h.liveSocial(project.ID)
	tasks := []models.Task{}
	if h.taskRepo != nil {
		if rows, err := h.taskRepo.FindAllByProject(project.ID); err == nil {
			tasks = rows
		}
	}
	reports := socialtoolkit.BuildContentInsights(live, tasks, limits)
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  len(reports.Posts) > 0 || reports.Tags.Status == "ok",
		"configured": true,
		"source":     "social_metrics",
		"message":    "Tagged post performance from live snapshots and calendar tags. Campaigns stay Not implemented.",
		"reports":    reports,
	}, nil)
}

func (h *SocialHandler) SocialAnalytics(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	live := h.liveSocial(project.ID)
	hist := h.socialHistory(project.ID)
	accounts := h.connectedAccounts(userID, project)
	reports := socialtoolkit.BuildAnalytics(live, hist, accounts, limits)
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  len(live) > 0,
		"configured": true,
		"source":     "social_metrics",
		"message":    "First-party KPIs from live connected accounts. PDF and email reports stay Not implemented.",
		"reports":    reports,
	}, nil)
}

func (h *SocialHandler) SocialInfluencer(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	_ = project
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	reports := socialtoolkit.BuildInfluencer(limits)
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  false,
		"configured": false,
		"source":     "none",
		"message":    "Influencer Analytics has no vendor. Discovery, campaigns, and fit scores stay Not implemented.",
		"reports":    reports,
	}, nil)
}

func (h *SocialHandler) SocialMediaMonitoring(c *gin.Context) {
	project, userID, ok := h.toolkitProject(c)
	if !ok {
		return
	}
	_ = project
	limits := h.toolkitPlan(userID, ptIsAdmin(c))
	reports := socialtoolkit.BuildMediaMonitoring(limits)
	utils.Success(c, gin.H{
		"limits":     limits,
		"available":  false,
		"configured": false,
		"source":     "none",
		"message":    "Media Monitoring has no listening corpus. Mentions and sentiment stay Not implemented.",
		"reports":    reports,
	}, nil)
}
