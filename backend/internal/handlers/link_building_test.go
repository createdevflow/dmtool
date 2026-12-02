package handlers

import (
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

func seedAnalyticsSnapshot(t *testing.T, seoRepo repository.SEORepository) {
	t.Helper()
	payload, _ := json.Marshal(services.BacklinkAnalyticsResult{
		Domain:         "example.com",
		Source:         "dataforseo",
		SummaryOK:      true,
		ReferringOK:    true,
		ReferringTotal: 2,
		Audit:          services.BacklinkAudit{Backlinks: 7, ReferringDomains: 2, Rank: 10, SpamScore: 4},
		Referring:      []services.ReferringDomain{{Domain: "news.site", Rank: 80, Backlinks: 3}},
		FetchedAt:      time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorBacklinkAnalyticsSnapshot(&models.VendorBacklinkAnalyticsSnapshot{
		Domain:       "example.com",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		Source:       "dataforseo",
		Payload:      string(payload),
		FetchedAt:    time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestReferringDomainsCacheOnly(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	seedAnalyticsSnapshot(t, seoRepo)
	fake := &configuredDFS{}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/referring-domains", withUser(u.ID, h.ReferringDomains))
	req := httptest.NewRequest(http.MethodGet, "/seo/referring-domains?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Total struct {
				Value *float64 `json:"value"`
			} `json:"total"`
			Referring []services.ReferringDomain `json:"referring"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available || data.Reports.Total.Value == nil || *data.Reports.Total.Value != 2 {
		t.Fatalf("got %+v", data)
	}
	if len(data.Reports.Referring) != 1 {
		t.Fatalf("referring %+v", data.Reports.Referring)
	}
	if fake.calls != 0 {
		t.Fatalf("GET must not call vendor, calls=%d", fake.calls)
	}
}

func TestBacklinkAuditEmptyHonesty(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/backlink-audit", withUser(u.ID, h.BacklinkAudit))
	req := httptest.NewRequest(http.MethodGet, "/seo/backlink-audit?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Toxicity struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"toxicity_score"`
			Authority struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"authority_score"`
			Email struct {
				Status string `json:"status"`
			} `json:"email"`
			TargetPages struct {
				Status string `json:"status"`
			} `json:"target_pages_lock"`
			LostFound struct {
				Status string `json:"status"`
			} `json:"lost_found_lock"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available {
		t.Error("available want false")
	}
	if data.Reports.Toxicity.Status != "not_implemented" || data.Reports.Toxicity.Value != nil {
		t.Fatalf("toxicity %+v", data.Reports.Toxicity)
	}
	if data.Reports.Authority.Status != "not_implemented" || data.Reports.Email.Status != "not_implemented" {
		t.Fatalf("authority/email %+v %+v", data.Reports.Authority, data.Reports.Email)
	}
	if data.Reports.TargetPages.Status != "locked" || data.Reports.LostFound.Status != "locked" {
		t.Fatalf("free locks %+v %+v", data.Reports.TargetPages, data.Reports.LostFound)
	}
}

func TestBacklinksFetchCountsCachedSearch(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	seedAnalyticsSnapshot(t, seoRepo)
	fake := &configuredDFS{}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/backlinks", withUser(u.ID, h.Backlinks))
	req := httptest.NewRequest(http.MethodGet, "/seo/backlinks?project_id="+itoa(p.ID)+"&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("cached fetch must not call vendor, calls=%d", fake.calls)
	}
	used, err := seoRepo.CountBacklinkAnalyticsRequests(u.ID, startOfUTCDay())
	if err != nil {
		t.Fatal(err)
	}
	if used != 1 {
		t.Fatalf("used=%d want 1", used)
	}
	var data struct {
		UsedToday int  `json:"used_today"`
		Cached    bool `json:"cached"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.UsedToday != 1 || !data.Cached {
		t.Fatalf("payload %+v", data)
	}
}
