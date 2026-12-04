package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"backend/internal/db"
	"backend/internal/models"
	"backend/internal/repository"

	"github.com/gin-gonic/gin"
)

type accountHarness struct {
	h     *AdminHandler
	owner *models.User
	staff *models.User
}

func newAccountHarness(t *testing.T) *accountHarness {
	t.Helper()
	gin.SetMode(gin.TestMode)
	database := db.Init(filepath.Join(t.TempDir(), "account.db"), true)
	t.Cleanup(func() {
		sql, _ := database.DB()
		_ = sql.Close()
	})
	staff := models.User{Name: "SA", Email: "sa@x", PasswordHash: "x", Role: models.RoleAdmin}
	owner := models.User{Name: "Owner", Email: "owner@x", PasswordHash: "x", Role: models.RoleOwner}
	if err := database.Create(&staff).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}
	h := NewAdminHandler(
		database,
		repository.NewUserRepository(database),
		repository.NewSubscriptionRepository(database),
		repository.NewPlanRepository(database),
		repository.NewAdminAuditLogRepository(database),
		nil, nil, nil,
	)
	return &accountHarness{h: h, owner: &owner, staff: &staff}
}

func (ah *accountHarness) router() *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", ah.staff.ID)
		c.Next()
	})
	r.GET("/admin/subscription-info", ah.h.SubscriptionInfo)
	r.GET("/admin/query-log", ah.h.QueryLog)
	r.GET("/admin/users/:id", ah.h.GetUser)
	r.GET("/admin/users/:id/units", ah.h.UserUnits)
	r.POST("/admin/users/:id/plan", ah.h.AssignPlan)
	return r
}

func getJSON(t *testing.T, r *gin.Engine, path string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, path, nil)
	r.ServeHTTP(w, req)
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode %s: %v body=%s", path, err, w.Body.String())
	}
	return w.Code, env
}

func postJSON(t *testing.T, r *gin.Engine, path string, body any) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode POST %s: %v body=%s", path, err, w.Body.String())
	}
	return w.Code, env
}

func dataMap(t *testing.T, env map[string]any) map[string]any {
	t.Helper()
	d, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("data missing: %#v", env)
	}
	return d
}

func TestSubscriptionInfo_ConfiguredFlag(t *testing.T) {
	ah := newAccountHarness(t)
	ah.h.SetDataForSEOConfigured(true)
	_, env := getJSON(t, ah.router(), "/admin/subscription-info")
	dfs, _ := dataMap(t, env)["dataforseo"].(map[string]any)
	if dfs["configured"] != true {
		t.Fatalf("configured = %v want true", dfs["configured"])
	}
}

func TestSubscriptionInfo_DataForSEOFalseAndZeroUsage(t *testing.T) {
	ah := newAccountHarness(t)
	code, env := getJSON(t, ah.router(), "/admin/subscription-info")
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	dfs, _ := d["dataforseo"].(map[string]any)
	if dfs["configured"] != false {
		t.Fatalf("dataforseo.configured = %v, want false", dfs["configured"])
	}
	if dfs["label"] != "DataForSEO Labs" {
		t.Fatalf("dataforseo.label = %v", dfs["label"])
	}
	usage, _ := d["platform_usage"].([]any)
	if len(usage) == 0 {
		t.Fatal("platform_usage empty")
	}
	for _, raw := range usage {
		row, _ := raw.(map[string]any)
		if row["used"] != float64(0) {
			t.Fatalf("%s used = %v, want 0", row["name"], row["used"])
		}
	}
	seats, _ := d["seats"].(map[string]any)
	if seats["status"] != "not_implemented" {
		t.Fatalf("seats.status = %v", seats["status"])
	}
}

func TestQueryLog_EmptyDoesNotInvent(t *testing.T) {
	ah := newAccountHarness(t)
	code, env := getJSON(t, ah.router(), "/admin/query-log")
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	entries, ok := d["entries"].([]any)
	if !ok {
		t.Fatalf("entries must be an array, got %T %v", d["entries"], d["entries"])
	}
	if len(entries) != 0 {
		t.Fatalf("empty log invented rows: %#v", entries)
	}
	if d["total"] != float64(0) {
		t.Fatalf("total = %v, want 0", d["total"])
	}
}

func TestQueryLog_ShowsInsertedKeywordOverview(t *testing.T) {
	ah := newAccountHarness(t)
	if err := ah.h.db.Create(&models.KeywordOverviewRequest{
		UserID:  ah.owner.ID,
		Keyword: "best crm",
	}).Error; err != nil {
		t.Fatal(err)
	}
	code, env := getJSON(t, ah.router(), "/admin/query-log")
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	entries, _ := d["entries"].([]any)
	if len(entries) != 1 {
		t.Fatalf("entries len=%d want 1 body=%v", len(entries), env)
	}
	row, _ := entries[0].(map[string]any)
	if row["query"] != "best crm" {
		t.Fatalf("query = %v", row["query"])
	}
	if row["report_type"] != "Keyword Overview" {
		t.Fatalf("report_type = %v", row["report_type"])
	}
	if row["database"] != "United States" {
		t.Fatalf("database = %v", row["database"])
	}
	hist, _ := row["historical"].(map[string]any)
	if hist["status"] != "not_implemented" {
		t.Fatalf("historical = %v", hist)
	}
	if row["email"] != ah.owner.Email {
		t.Fatalf("email = %v", row["email"])
	}

	_, filtered := getJSON(t, ah.router(), "/admin/query-log?search=crm")
	if len(dataMap(t, filtered)["entries"].([]any)) != 1 {
		t.Fatal("search=crm missed the row")
	}
	_, miss := getJSON(t, ah.router(), "/admin/query-log?search=zzzz")
	if len(dataMap(t, miss)["entries"].([]any)) != 0 {
		t.Fatal("search=zzzz invented a match")
	}
}

func TestQueryLog_ShowsInsertedToolkitRows(t *testing.T) {
	ah := newAccountHarness(t)
	uid := ah.owner.ID
	if err := ah.h.db.Create(&models.ContentToolkitRequest{UserID: uid, Kind: "seo_toolkit", Seed: "blog ideas"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ah.h.db.Create(&models.PromptResearchRequest{UserID: uid, Keyword: "crm prompts"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ah.h.db.Create(&models.BrandPerformanceRequest{UserID: uid, Domain: "acme.com"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ah.h.db.Create(&models.SocialTrackerRequest{UserID: uid, Handle: "acme", Platform: "instagram"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ah.h.db.Create(&models.PageInspectRequest{UserID: uid, URL: "https://acme.com/pricing"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ah.h.db.Create(&models.DomainRankRequest{UserID: uid, Domain: "acme.com"}).Error; err != nil {
		t.Fatal(err)
	}

	_, env := getJSON(t, ah.router(), "/admin/query-log")
	entries, _ := dataMap(t, env)["entries"].([]any)
	if len(entries) != 6 {
		t.Fatalf("entries len=%d want 6 body=%v", len(entries), env)
	}
	got := map[string]string{}
	for _, raw := range entries {
		row, _ := raw.(map[string]any)
		rt, _ := row["report_type"].(string)
		q, _ := row["query"].(string)
		got[rt] = q
	}
	want := map[string]string{
		"Content Toolkit":   "blog ideas",
		"Prompt Research":   "crm prompts",
		"Brand Performance": "acme.com",
		"Social Tracker":    "acme",
		"SEOquake":          "https://acme.com/pricing",
		"Domain Rank":       "acme.com",
	}
	for rt, q := range want {
		if got[rt] != q {
			t.Errorf("%s query = %q want %q", rt, got[rt], q)
		}
	}

	_, filtered := getJSON(t, ah.router(), "/admin/query-log?report_type=Content+Toolkit")
	filt := dataMap(t, filtered)["entries"].([]any)
	if len(filt) != 1 {
		t.Fatalf("report_type=Content Toolkit len=%d want 1", len(filt))
	}
	row, _ := filt[0].(map[string]any)
	if row["report_type"] != "Content Toolkit" || row["query"] != "blog ideas" {
		t.Fatalf("filtered row = %#v", row)
	}
}

func TestIntegrationsStatus_VendorFlags(t *testing.T) {
	ah := newAccountHarness(t)
	ah.h.SetDataForSEOConfigured(true)
	ah.h.SetOpenAIConfigured(true)
	ah.h.SetRapidAPIConfigured(false)
	r := gin.New()
	r.GET("/admin/integrations/status", ah.h.IntegrationsStatus)
	code, env := getJSON(t, r, "/admin/integrations/status")
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	openai, _ := d["openai"].(map[string]any)
	if openai["configured"] != true {
		t.Fatalf("openai.configured = %v want true", openai["configured"])
	}
	if openai["label"] != "OpenAI / LLM" {
		t.Fatalf("openai.label = %v", openai["label"])
	}
	rapid, _ := d["rapidapi"].(map[string]any)
	if rapid["configured"] != false {
		t.Fatalf("rapidapi.configured = %v want false", rapid["configured"])
	}
	if rapid["label"] != "RapidAPI" {
		t.Fatalf("rapidapi.label = %v", rapid["label"])
	}
	dfs, _ := d["dataforseo"].(map[string]any)
	if dfs["configured"] != true {
		t.Fatalf("dataforseo.configured = %v want true", dfs["configured"])
	}
}

func TestUserUnits_FreePlanTenPerDay(t *testing.T) {
	ah := newAccountHarness(t)
	code, env := getJSON(t, ah.router(), fmt.Sprintf("/admin/users/%d/units", ah.owner.ID))
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	if d["plan_code"] != models.PlanCodeFree {
		t.Fatalf("plan_code = %v", d["plan_code"])
	}
	if d["plan_label"] != "Free" {
		t.Fatalf("plan_label = %v", d["plan_label"])
	}
	if d["staff_admin"] != false {
		t.Fatalf("staff_admin = %v", d["staff_admin"])
	}
	ko := toolByName(t, d, "Keyword Overview")
	if ko["limit"] != float64(10) {
		t.Fatalf("KO limit = %v want 10", ko["limit"])
	}
	if ko["used"] != float64(0) {
		t.Fatalf("KO used = %v want 0", ko["used"])
	}
	if ko["remaining"] != float64(10) {
		t.Fatalf("KO remaining = %v want 10", ko["remaining"])
	}
	if ko["period"] != "day" {
		t.Fatalf("KO period = %v", ko["period"])
	}
}

func TestUserUnits_StaffTargetUsesAdvanced(t *testing.T) {
	ah := newAccountHarness(t)
	code, env := getJSON(t, ah.router(), fmt.Sprintf("/admin/users/%d/units", ah.staff.ID))
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	if d["plan_label"] != "Advanced" {
		t.Fatalf("plan_label = %v want Advanced", d["plan_label"])
	}
	if d["staff_admin"] != true {
		t.Fatalf("staff_admin = %v", d["staff_admin"])
	}
	ko := toolByName(t, d, "Keyword Overview")
	if ko["limit"] != float64(10000) {
		t.Fatalf("staff KO limit = %v want 10000", ko["limit"])
	}
}

func TestAssignPlan_ChangesCapsAndHonesty(t *testing.T) {
	ah := newAccountHarness(t)
	r := ah.router()
	code, env := postJSON(t, r, fmt.Sprintf("/admin/users/%d/plan", ah.owner.ID), map[string]string{
		"plan_code": models.PlanCodeProMonthly,
	})
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	honesty, _ := d["honesty"].(string)
	if honesty == "" {
		t.Fatal("missing honesty")
	}
	units, _ := d["units"].(map[string]any)
	if units["plan_code"] != models.PlanCodeProMonthly {
		t.Fatalf("plan_code = %v", units["plan_code"])
	}
	if units["plan_label"] != "SEO" {
		t.Fatalf("plan_label = %v want SEO", units["plan_label"])
	}
	ko := toolByName(t, units, "Keyword Overview")
	if ko["limit"] != float64(3000) {
		t.Fatalf("after assign KO limit = %v want 3000", ko["limit"])
	}

	bad, badEnv := postJSON(t, r, fmt.Sprintf("/admin/users/%d/plan", ah.owner.ID), map[string]string{
		"plan_code": "business",
	})
	if bad != http.StatusBadRequest {
		t.Fatalf("invalid plan status=%d env=%v", bad, badEnv)
	}
}

func TestGetUser_IncludesUnits(t *testing.T) {
	ah := newAccountHarness(t)
	code, env := getJSON(t, ah.router(), fmt.Sprintf("/admin/users/%d", ah.owner.ID))
	if code != http.StatusOK {
		t.Fatalf("status=%d env=%v", code, env)
	}
	d := dataMap(t, env)
	units, ok := d["units"].(map[string]any)
	if !ok {
		t.Fatalf("units missing: %#v", d)
	}
	if units["plan_label"] != "Free" {
		t.Fatalf("units.plan_label = %v", units["plan_label"])
	}
}

func TestUserUnits_UsedTodayFromStoredRow(t *testing.T) {
	ah := newAccountHarness(t)
	if err := ah.h.db.Create(&models.KeywordOverviewRequest{
		UserID:  ah.owner.ID,
		Keyword: "crm software",
	}).Error; err != nil {
		t.Fatal(err)
	}
	_, env := getJSON(t, ah.router(), fmt.Sprintf("/admin/users/%d/units", ah.owner.ID))
	ko := toolByName(t, dataMap(t, env), "Keyword Overview")
	if ko["used"] != float64(1) {
		t.Fatalf("used = %v want 1", ko["used"])
	}
	if ko["remaining"] != float64(9) {
		t.Fatalf("remaining = %v want 9", ko["remaining"])
	}
}

func toolByName(t *testing.T, d map[string]any, name string) map[string]any {
	t.Helper()
	tools, _ := d["tools"].([]any)
	for _, raw := range tools {
		row, _ := raw.(map[string]any)
		if row["name"] == name {
			return row
		}
	}
	t.Fatalf("tool %q not found in %#v", name, tools)
	return nil
}
