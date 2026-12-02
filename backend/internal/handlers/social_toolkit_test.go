package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

type fakeLiveScraper struct {
	profile *services.PublicProfileData
	err     error
	calls   int
}

func (f *fakeLiveScraper) FetchInstagramPublic(string) (*services.PublicProfileData, error) {
	return f.FetchInstagramPublicLive("")
}
func (f *fakeLiveScraper) FetchInstagramPublicLive(string) (*services.PublicProfileData, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.profile, nil
}

func newToolkitHandler(t *testing.T) (*SocialHandler, *models.User, *models.Project, *gin.Engine, repository.SocialToolkitRepository) {
	t.Helper()
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSocialHandler(
		repository.NewProjectRepository(database),
		repository.NewMetricRepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil, "", "", nil,
	)
	h.SetSEORepo(repository.NewSEORepository(database))
	h.SetTaskRepo(repository.NewTaskRepository(database))
	tk := repository.NewSocialToolkitRepository(database)
	h.SetToolkitRepo(tk)
	r := gin.New()
	r.GET("/social/dashboard", withUser(u.ID, h.SocialDashboard))
	r.GET("/social/poster", withUser(u.ID, h.SocialPoster))
	r.POST("/social/poster", withUser(u.ID, h.CreateSocialPoster))
	r.GET("/social/tracker", withUser(u.ID, h.SocialTracker))
	r.POST("/social/tracker", withUser(u.ID, h.AddSocialTracker))
	r.GET("/social/content-insights", withUser(u.ID, h.SocialContentInsights))
	r.GET("/social/analytics", withUser(u.ID, h.SocialAnalytics))
	r.GET("/social/influencer", withUser(u.ID, h.SocialInfluencer))
	r.GET("/social/media-monitoring", withUser(u.ID, h.SocialMediaMonitoring))
	return h, u, p, r, tk
}

func TestSocialDashboardNeverInventsAITips(t *testing.T) {
	_, u, p, r, _ := newToolkitHandler(t)
	_ = u
	req := httptest.NewRequest(http.MethodGet, "/social/dashboard?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			AIPostingTips struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"ai_posting_tips"`
			Audience struct {
				Status string `json:"status"`
			} `json:"audience"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available {
		t.Error("available want false without live metrics")
	}
	if data.Reports.AIPostingTips.Status != "not_implemented" || data.Reports.AIPostingTips.Value != nil {
		t.Fatalf("ai tips %+v", data.Reports.AIPostingTips)
	}
	if data.Reports.Audience.Status != "empty" {
		t.Fatalf("audience %+v", data.Reports.Audience)
	}
}

func TestSocialDashboardHidesSimulated(t *testing.T) {
	h, _, p, r, _ := newToolkitHandler(t)
	if err := h.metricRepo.CreateSocialMetric(&models.SocialMetric{
		ProjectID: p.ID, Platform: "instagram", Followers: 999, IsSimulated: true, RecordedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.metricRepo.CreateSocialMetric(&models.SocialMetric{
		ProjectID: p.ID, Platform: "instagram", Followers: 40, Reach: 8, IsSimulated: false, RecordedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/social/dashboard?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Audience struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"audience"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available || data.Reports.Audience.Value == nil || *data.Reports.Audience.Value != 40 {
		t.Fatalf("want live 40 got %+v", data)
	}
}

func TestSocialInfluencerNeverInventsFitScore(t *testing.T) {
	_, _, p, r, _ := newToolkitHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/social/influencer?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			FitScore struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"fit_score"`
			Discovery struct {
				Status string `json:"status"`
			} `json:"discovery"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available {
		t.Error("available want false")
	}
	if data.Reports.FitScore.Status != "not_implemented" || data.Reports.FitScore.Value != nil {
		t.Fatalf("fit %+v", data.Reports.FitScore)
	}
	if data.Reports.Discovery.Status != "locked" {
		t.Fatalf("free discovery want locked %+v", data.Reports.Discovery)
	}
}

func TestSocialMediaMonitoringNoMentions(t *testing.T) {
	_, _, p, r, _ := newToolkitHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/social/media-monitoring?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Reports struct {
			Mentions struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"mentions"`
			Sentiment struct {
				Status string `json:"status"`
			} `json:"sentiment"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Reports.Mentions.Value != nil || data.Reports.Sentiment.Status != "not_implemented" {
		t.Fatalf("%+v", data.Reports)
	}
}

func TestSocialTrackerGETDoesNotBill(t *testing.T) {
	h, u, p, r, tk := newToolkitHandler(t)
	_ = h
	req := httptest.NewRequest(http.MethodGet, "/social/tracker?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	used, err := tk.CountTrackerRequests(u.ID, startOfUTCDay())
	if err != nil || used != 0 {
		t.Fatalf("used=%d err=%v", used, err)
	}
}

func TestSocialTrackerFetchBillsAndDropsSimulated(t *testing.T) {
	h, u, p, r, tk := newToolkitHandler(t)
	scraper := &fakeLiveScraper{profile: &services.PublicProfileData{Username: "acme", IsSimulated: true, Followers: 500}}
	h.scraperService = scraper
	body, _ := json.Marshal(map[string]any{"project_id": p.ID, "handle": "acme", "platform": "instagram"})
	add := httptest.NewRequest(http.MethodPost, "/social/tracker", bytes.NewReader(body))
	add.Header.Set("Content-Type", "application/json")
	aw := httptest.NewRecorder()
	r.ServeHTTP(aw, add)
	if aw.Code != http.StatusOK {
		t.Fatalf("add status=%d body=%s", aw.Code, aw.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/social/tracker?project_id="+itoa(p.ID)+"&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	used, err := tk.CountTrackerRequests(u.ID, startOfUTCDay())
	if err != nil || used != 1 {
		t.Fatalf("used=%d err=%v", used, err)
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Rows []struct {
				OK        bool `json:"ok"`
				Followers struct {
					Status string   `json:"status"`
					Value  *float64 `json:"value"`
				} `json:"followers"`
			} `json:"rows"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available {
		t.Fatal("simulated scrape must not mark available")
	}
	if len(data.Reports.Rows) != 1 || data.Reports.Rows[0].Followers.Value != nil {
		t.Fatalf("rows %+v", data.Reports.Rows)
	}
}

func TestCreateSocialPosterRejectsTikTok(t *testing.T) {
	_, _, p, r, _ := newToolkitHandler(t)
	body, _ := json.Marshal(map[string]any{"project_id": p.ID, "title": "x", "platform": "tiktok"})
	req := httptest.NewRequest(http.MethodPost, "/social/poster", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == http.StatusOK {
		t.Fatalf("tiktok must fail body=%s", w.Body.String())
	}
}

func TestCreateSocialPosterInstagram(t *testing.T) {
	_, _, p, r, _ := newToolkitHandler(t)
	due := time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339)
	body, _ := json.Marshal(map[string]any{
		"project_id": p.ID, "title": "Sale", "platform": "instagram", "caption": "hi", "due_date": due,
	})
	req := httptest.NewRequest(http.MethodPost, "/social/poster", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestSocialPosterChromeExtensionNotImplemented(t *testing.T) {
	_, _, p, r, _ := newToolkitHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/social/poster?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Reports struct {
			ChromeExtension struct {
				Status string `json:"status"`
			} `json:"chrome_extension"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Reports.ChromeExtension.Status != "not_implemented" {
		t.Fatalf("%+v", data.Reports.ChromeExtension)
	}
}
