package handlers

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"backend/internal/aivisibility"
	"backend/internal/contenttoolkit"
	"backend/internal/domainoverview"
	"backend/internal/keywordmagic"
	"backend/internal/keywordoverview"
	"backend/internal/keywordstrategy"
	"backend/internal/linkbuilding"
	"backend/internal/models"
	"backend/internal/organicrankings"
	"backend/internal/savedkeywords"
	"backend/internal/toppages"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SubscriptionInfo is the Semrush Subscription Info page for staff.
// Unit caps come from plan code. Usage counts are real request rows.
// Seats, API unit purchases, and Stripe charges stay Not implemented.
func (h *AdminHandler) SubscriptionInfo(c *gin.Context) {
	var userCount int64
	if h.db != nil {
		h.db.Model(&models.User{}).Count(&userCount)
	}
	day := startOfUTCDay()
	month := startOfUTCMonth()
	utils.Success(c, gin.H{
		"dataforseo": vendorEnvFlag(h.dfsConfigured, "DataForSEO Labs"),
		"seats": gin.H{
			"used":   userCount,
			"limit":  userCount,
			"status": "not_implemented",
			"label":  "Not implemented",
			"hint":   "Semrush extra seats are not in DMTool. Each signup is its own account.",
		},
		"sharing": gin.H{
			"mode":   "per_account",
			"status": "not_implemented",
			"label":  "Not implemented",
			"hint":   "Shared vs individual unit pools need team seats.",
		},
		"api_units": gin.H{
			"status": "not_implemented",
			"label":  "Not implemented",
			"hint":   "Semrush API units are a separate product. Vendor spend is DataForSEO.",
		},
		"platform_usage": []gin.H{
			h.platformUnit("Keyword Overview", "keyword_overview_requests", day, false),
			h.platformUnit("Keyword Magic Tool", "keyword_magic_requests", day, false),
			h.platformUnit("Keyword Strategy Builder", "keyword_strategy_requests", month, true),
			h.platformUnit("Saved Keywords", "saved_keyword_requests", day, false),
			h.platformUnit("Domain Overview", "domain_overview_requests", day, false),
			h.platformUnit("Organic Rankings", "organic_rankings_requests", day, false),
			h.platformUnit("Top Pages", "top_pages_requests", day, false),
			h.platformUnit("Backlink Analytics", "backlink_analytics_requests", day, false),
			h.platformUnit("Referring Domains", "referring_domains_requests", day, false),
			h.platformUnit("Backlink Audit", "backlink_audit_requests", day, false),
			h.platformUnit("Prompt Research", "prompt_research_requests", day, false),
			h.platformUnit("Brand Performance", "brand_performance_requests", day, false),
			h.platformUnit("Content Toolkit", "content_toolkit_requests", day, false),
		},
		"plan_catalog": []gin.H{
			{"plan_code": models.PlanCodeFree, "plan_label": "Free", "reports_per_day": 10},
			{"plan_code": models.PlanCodeProMonthly, "plan_label": "SEO", "reports_per_day": 3000},
			{"plan_code": models.PlanCodeProYearly, "plan_label": "Pro+", "reports_per_day": 5000},
		},
		"honesty": "Limits follow each user's plan (Free 10 / SEO 3,000 / Pro+ 5,000 / staff Advanced 10,000). " +
			"Usage is counted from stored Search rows. Empty stays —.",
	}, nil)
}

// QueryLog lists stored Search rows (Semrush Query Log).
func (h *AdminHandler) QueryLog(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	size, _ := strconv.Atoi(c.DefaultQuery("size", "25"))
	if size < 1 || size > 200 {
		size = 25
	}
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	reportType := strings.TrimSpace(c.Query("report_type"))
	search := strings.TrimSpace(c.Query("search"))

	union := `
SELECT user_id, created_at, query, report_type FROM (
  SELECT user_id, created_at, keyword AS query, 'Keyword Overview' AS report_type FROM keyword_overview_requests
  UNION ALL
  SELECT user_id, created_at, keyword, 'Keyword Magic Tool' FROM keyword_magic_requests
  UNION ALL
  SELECT user_id, created_at, seeds, 'Keyword Strategy Builder' FROM keyword_strategy_requests
  UNION ALL
  SELECT user_id, created_at, keywords, 'Saved Keywords' FROM saved_keyword_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Domain Overview' FROM domain_overview_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Organic Rankings' FROM organic_rankings_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Top Pages' FROM top_pages_requests
  UNION ALL
  SELECT user_id, created_at, keyword, 'Topic Research' FROM topic_research_requests
  UNION ALL
  SELECT user_id, created_at, keywords, 'SEO Content Template' FROM content_template_requests
  UNION ALL
  SELECT user_id, created_at, title, 'SEO Writing Assistant' FROM swa_documents
  UNION ALL
  SELECT user_id, created_at, domain, 'Backlink Analytics' FROM backlink_analytics_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Referring Domains' FROM referring_domains_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Backlink Audit' FROM backlink_audit_requests
  UNION ALL
  SELECT user_id, created_at, keyword, 'Prompt Research' FROM prompt_research_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Brand Performance' FROM brand_performance_requests
  UNION ALL
  SELECT user_id, created_at, seed, 'Content Toolkit' FROM content_toolkit_requests
  UNION ALL
  SELECT user_id, created_at, handle, 'Social Tracker' FROM social_tracker_requests
  UNION ALL
  SELECT user_id, created_at, url, 'SEOquake' FROM page_inspect_requests
  UNION ALL
  SELECT user_id, created_at, domain, 'Domain Rank' FROM domain_rank_requests
) q`
	where := []string{"1=1"}
	args := []any{}
	if userID > 0 {
		where = append(where, "q.user_id = ?")
		args = append(args, uint(userID))
	}
	if reportType != "" {
		where = append(where, "q.report_type = ?")
		args = append(args, reportType)
	}
	if search != "" {
		where = append(where, "q.query LIKE ?")
		args = append(args, "%"+search+"%")
	}
	filter := strings.Join(where, " AND ")

	var total int64
	countSQL := "SELECT COUNT(*) FROM (" + union + ") q WHERE " + filter
	if h.db != nil {
		_ = h.db.Raw(countSQL, args...).Scan(&total).Error
	}

	type row struct {
		UserID     uint      `json:"user_id"`
		Email      string    `json:"email"`
		Name       string    `json:"name"`
		CreatedAt  time.Time `json:"created_at"`
		Query      string    `json:"query"`
		ReportType string    `json:"report_type"`
	}
	list := []row{}
	offset := (page - 1) * size
	listSQL := `SELECT q.user_id, COALESCE(users.email,'') AS email, COALESCE(users.name,'') AS name,
		q.created_at, q.query, q.report_type
		FROM (` + union + `) q
		LEFT JOIN users ON users.id = q.user_id
		WHERE ` + filter + `
		ORDER BY q.created_at DESC
		LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), size, offset)
	if h.db != nil {
		_ = h.db.Raw(listSQL, listArgs...).Scan(&list).Error
	}
	if list == nil {
		list = []row{}
	}

	out := make([]gin.H, 0, len(list))
	for _, r := range list {
		out = append(out, gin.H{
			"user_id":     r.UserID,
			"email":       r.Email,
			"name":        r.Name,
			"created_at":  r.CreatedAt,
			"query":       r.Query,
			"report_type": r.ReportType,
			"database":    "United States",
			"language":    "en",
			"device":      "desktop",
			"historical":  gin.H{"status": "not_implemented", "label": "Not implemented"},
		})
	}
	utils.Success(c, gin.H{
		"entries": out,
		"total":   total,
		"page":    page,
		"size":    size,
		"honesty": "Query Log is stored Search rows (Google United States desktop). Empty stays —.",
	}, nil)
}

// UserUnits is Semrush's per-user unit allocation view (read-only caps from plan).
func (h *AdminHandler) UserUnits(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user id", "INVALID_ID")
		return
	}
	u, err := h.userRepo.FindByID(uint(id))
	if err != nil || u == nil {
		utils.NotFound(c, "User not found")
		return
	}
	var sub *models.Subscription
	if h.subRepo != nil {
		sub, _ = h.subRepo.FindLatestByUser(u.ID)
	}
	utils.Success(c, h.userUnitsPayload(u, sub), nil)
}

// AssignPlan sets a user's plan so unit caps change. Stripe charge stays Not implemented.
func (h *AdminHandler) AssignPlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user id", "INVALID_ID")
		return
	}
	var req struct {
		PlanCode string `json:"plan_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, err)
		return
	}
	code := strings.TrimSpace(req.PlanCode)
	if code != models.PlanCodeFree && code != models.PlanCodeProMonthly && code != models.PlanCodeProYearly {
		utils.BadRequest(c, "plan_code must be free, pro_monthly, or pro_yearly", "INVALID_PLAN")
		return
	}
	u, err := h.userRepo.FindByID(uint(id))
	if err != nil || u == nil {
		utils.NotFound(c, "User not found")
		return
	}
	if h.planRepo == nil || h.subRepo == nil {
		utils.InternalError(c, "Billing store unavailable")
		return
	}
	plan, err := h.planRepo.FindByCode(code)
	if err != nil || plan == nil {
		utils.NotFound(c, "Plan not found")
		return
	}
	existing, err := h.subRepo.FindLatestByUser(u.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		utils.InternalError(c, "Failed to load subscription")
		return
	}
	before := ""
	if existing != nil {
		before = existing.PlanCode
	}
	now := time.Now().UTC()
	if existing == nil {
		if err := h.subRepo.Create(&models.Subscription{
			UserID:   u.ID,
			PlanCode: plan.Code,
			Status:   models.SubscriptionStatusActive,
			StartsAt: now,
		}); err != nil {
			utils.InternalError(c, "Failed to assign plan")
			return
		}
	} else {
		if err := h.subRepo.UpdatePlanAndStatus(u.ID, plan.Code, models.SubscriptionStatusActive); err != nil {
			utils.InternalError(c, "Failed to assign plan")
			return
		}
	}
	h.writeAudit(c, u.ID, "user.plan.assign", map[string]any{
		"before": before,
		"after":  plan.Code,
	})
	updated, _ := h.subRepo.FindLatestByUser(u.ID)
	utils.Success(c, gin.H{
		"user_id":      u.ID,
		"subscription": updated,
		"units":        h.userUnitsPayload(u, updated),
		"honesty":      "Plan assignment changes unit caps. It does not charge a card.",
	}, nil)
}

func (h *AdminHandler) userUnitsPayload(u *models.User, sub *models.Subscription) gin.H {
	planCode := models.PlanCodeFree
	if sub != nil && sub.PlanCode != "" {
		planCode = sub.PlanCode
	}
	isStaff := u != nil && u.Role == models.RoleAdmin
	ko := keywordoverview.ForPlan(planCode, isStaff)
	km := keywordmagic.ForPlan(planCode, isStaff)
	ks := keywordstrategy.ForPlan(planCode, isStaff)
	sk := savedkeywords.ForPlan(planCode, isStaff)
	do := domainoverview.ForPlan(planCode, isStaff)
	or := organicrankings.ForPlan(planCode, isStaff)
	tp := toppages.ForPlan(planCode, isStaff)
	ba, rd, au := linkbuilding.ForPlan(planCode, isStaff)
	av := aivisibility.ForPlan(planCode, isStaff)
	day := startOfUTCDay()
	month := startOfUTCMonth()
	week := time.Now().UTC().AddDate(0, 0, -7)
	auditLimit := 1
	if au.UnlimitedRun {
		auditLimit = 100000
	}
	uid := uint(0)
	if u != nil {
		uid = u.ID
	}
	return gin.H{
		"plan_code":   planCode,
		"plan_label":  ko.PlanLabel,
		"staff_admin": isStaff,
		"staff_hint": func() string {
			if isStaff {
				return "Staff admin uses Advanced caps regardless of plan."
			}
			return ""
		}(),
		"tools": []gin.H{
			h.userTool("Keyword Overview", "keyword_overview_requests", uid, day, ko.RequestsPerDay, false),
			h.userTool("Keyword Magic Tool", "keyword_magic_requests", uid, day, km.RequestsPerDay, false),
			h.userTool("Keyword Strategy Builder", "keyword_strategy_requests", uid, month, ks.ActionsPerMonth, true),
			h.userTool("Saved Keywords", "saved_keyword_requests", uid, day, sk.AddsPerDay, false),
			h.userTool("Domain Overview", "domain_overview_requests", uid, day, do.RequestsPerDay, false),
			h.userTool("Organic Rankings", "organic_rankings_requests", uid, day, or.RequestsPerDay, false),
			h.userTool("Top Pages", "top_pages_requests", uid, day, tp.RequestsPerDay, false),
			h.userTool("Backlink Analytics", "backlink_analytics_requests", uid, day, ba.RequestsPerDay, false),
			h.userTool("Referring Domains", "referring_domains_requests", uid, day, rd.RequestsPerDay, false),
			h.userTool("Backlink Audit", "backlink_audit_requests", uid, week, auditLimit, false),
			h.userTool("Prompt Research", "prompt_research_requests", uid, day, av.RequestsPerDay, false),
			h.userTool("Brand Performance", "brand_performance_requests", uid, day, av.RequestsPerDay, false),
			h.userTool("Content Toolkit", "content_toolkit_requests", uid, day, contenttoolkit.ForPlan(planCode, isStaff).RequestsPerDay, false),
		},
		"locked": []gin.H{
			{"key": "individual_allocation", "status": "not_implemented", "label": "Not implemented", "hint": "Per-user unit split needs team seats."},
			{"key": "invite_users", "status": "not_implemented", "label": "Not implemented"},
			{"key": "buy_seats", "status": "not_implemented", "label": "Not implemented"},
			{"key": "guests", "status": "not_implemented", "label": "Not implemented"},
			{"key": "full_sharing", "status": "not_implemented", "label": "Not implemented"},
		},
		"honesty": "Caps follow this user's plan. Used counts are stored Search rows for the current UTC day (or month for Strategy Builder). Empty stays —.",
	}
}

func (h *AdminHandler) userTool(name, table string, userID uint, since time.Time, limit int, monthly bool) gin.H {
	used := h.countTable(table, userID, since)
	remaining := limit - used
	if remaining < 0 {
		remaining = 0
	}
	period := "day"
	if monthly {
		period = "month"
	}
	return gin.H{
		"name":      name,
		"used":      used,
		"limit":     limit,
		"remaining": remaining,
		"period":    period,
	}
}

func (h *AdminHandler) platformUnit(name, table string, since time.Time, monthly bool) gin.H {
	period := "day"
	if monthly {
		period = "month"
	}
	return gin.H{
		"name":   name,
		"used":   h.countTable(table, 0, since),
		"period": period,
	}
}

func (h *AdminHandler) countTable(table string, userID uint, since time.Time) int {
	if h.db == nil {
		return 0
	}
	var n int64
	q := h.db.Table(table)
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if !since.IsZero() {
		q = q.Where("created_at >= ?", since)
	}
	_ = q.Count(&n).Error
	return int(n)
}
