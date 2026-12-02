package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/models"
	"backend/internal/positiontracking"
	"backend/internal/repository"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

type fakeInspectCrawler struct {
	result *services.PageInspectResult
	err    error
	calls  int
}

func (f *fakeInspectCrawler) Crawl(string) (*services.AuditResult, error) {
	return &services.AuditResult{}, nil
}
func (f *fakeInspectCrawler) CrawlSite(string, services.SiteCrawlOptions) (*services.SiteCrawlResult, error) {
	return &services.SiteCrawlResult{}, nil
}
func (f *fakeInspectCrawler) InspectOnPage(string) (*services.PageInspectResult, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if f.result == nil {
		return &services.PageInspectResult{}, nil
	}
	return f.result, nil
}

func TestSensorNeverInventsMarketScore(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/sensor", withUser(u.ID, h.Sensor))
	req := httptest.NewRequest(http.MethodGet, "/seo/sensor?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			MarketScore struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"market_score"`
			Personal struct {
				Score struct {
					Status string   `json:"status"`
					Value  *float64 `json:"value"`
				} `json:"score"`
			} `json:"personal"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available {
		t.Error("available want false without campaign")
	}
	if data.Reports.MarketScore.Status != "not_implemented" || data.Reports.MarketScore.Value != nil {
		t.Fatalf("market %+v", data.Reports.MarketScore)
	}
	if data.Reports.Personal.Score.Status != "not_implemented" || data.Reports.Personal.Score.Value != nil {
		t.Fatalf("personal score %+v", data.Reports.Personal.Score)
	}
}

func TestSensorPersonalFromPositionTracking(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	snap := positiontracking.Snapshot{
		Source: "dataforseo_serp",
		Keywords: []positiontracking.KeywordRow{
			{Keyword: "seo tools", Position: 5, OK: true},
		},
	}
	raw, _ := json.Marshal(snap)
	if err := seoRepo.SavePositionTrackingCampaign(&models.PositionTrackingCampaign{
		ProjectID:    p.ID,
		Domain:       "example.com",
		LocationName: "United States",
		LocationCode: 2840,
		LanguageCode: "en",
		Device:       "desktop",
		Engine:       "google",
		SnapshotJSON: string(raw),
	}); err != nil {
		t.Fatal(err)
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/sensor", withUser(u.ID, h.Sensor))
	req := httptest.NewRequest(http.MethodGet, "/seo/sensor?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			MarketScore struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"market_score"`
			Personal struct {
				Tracked struct {
					Value *float64 `json:"value"`
				} `json:"tracked"`
				Score struct {
					Status string   `json:"status"`
					Value  *float64 `json:"value"`
				} `json:"score"`
			} `json:"personal"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available {
		t.Fatal("available want true")
	}
	if data.Reports.MarketScore.Value != nil || data.Reports.Personal.Score.Value != nil {
		t.Fatal("must not invent Sensor 0–10")
	}
	if data.Reports.Personal.Tracked.Value == nil || *data.Reports.Personal.Tracked.Value != 1 {
		t.Fatalf("tracked %+v", data.Reports.Personal.Tracked)
	}
}

func TestSEOquakeCacheOnlyGET(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	crawler := &fakeInspectCrawler{result: &services.PageInspectResult{
		URL: "https://example.com", StatusCode: 200, Title: "Example", FetchedAt: time.Now().UTC(), Source: "crawler",
	}}
	payload, _ := json.Marshal(crawler.result)
	if err := seoRepo.SaveVendorPageInspectSnapshot(&models.VendorPageInspectSnapshot{
		URL: "https://example.com", Source: "crawler", Payload: string(payload), FetchedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		nil, crawler, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/seoquake", withUser(u.ID, h.SEOquake))
	req := httptest.NewRequest(http.MethodGet, "/seo/seoquake?project_id="+itoa(p.ID)+"&url=https://example.com", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if crawler.calls != 0 {
		t.Fatalf("GET must not crawl, calls=%d", crawler.calls)
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Semrush struct {
				Authority struct {
					Status string   `json:"status"`
					Value  *float64 `json:"value"`
				} `json:"authority_score"`
				SemrushRank struct {
					Status string `json:"status"`
				} `json:"semrush_rank"`
			} `json:"semrush"`
			SERPOverlay struct {
				Status string `json:"status"`
			} `json:"serp_overlay"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available {
		t.Fatal("cached inspect should be available")
	}
	if data.Reports.Semrush.Authority.Status != "not_implemented" || data.Reports.Semrush.Authority.Value != nil {
		t.Fatalf("authority %+v", data.Reports.Semrush.Authority)
	}
	if data.Reports.Semrush.SemrushRank.Status != "not_implemented" || data.Reports.SERPOverlay.Status != "not_implemented" {
		t.Fatal("extension metrics must stay unimplemented")
	}
}

func TestSEOquakeFetchCountsCachedInspect(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	crawler := &fakeInspectCrawler{result: &services.PageInspectResult{
		URL: "https://example.com", StatusCode: 200, Title: "Example", FetchedAt: time.Now().UTC(), Source: "crawler",
	}}
	payload, _ := json.Marshal(crawler.result)
	if err := seoRepo.SaveVendorPageInspectSnapshot(&models.VendorPageInspectSnapshot{
		URL: "https://example.com", Source: "crawler", Payload: string(payload), FetchedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		nil, crawler, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/seoquake", withUser(u.ID, h.SEOquake))
	req := httptest.NewRequest(http.MethodGet, "/seo/seoquake?project_id="+itoa(p.ID)+"&url=https://example.com&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if crawler.calls != 0 {
		t.Fatalf("cached fetch must not crawl, calls=%d", crawler.calls)
	}
	used, err := seoRepo.CountPageInspectRequests(u.ID, startOfUTCDay())
	if err != nil {
		t.Fatal(err)
	}
	if used != 1 {
		t.Fatalf("used=%d want 1", used)
	}
}

func TestSemrushRankNeverInventsOrdinal(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/semrush-rank", withUser(u.ID, h.SemrushRank))
	req := httptest.NewRequest(http.MethodGet, "/seo/semrush-rank?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			SemrushRank struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"semrush_rank"`
			GlobalLeaderboard struct {
				Status string `json:"status"`
			} `json:"global_leaderboard"`
			Authority struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"authority_score"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Reports.SemrushRank.Status != "not_implemented" || data.Reports.SemrushRank.Value != nil {
		t.Fatalf("semrush rank %+v", data.Reports.SemrushRank)
	}
	if data.Reports.GlobalLeaderboard.Status != "not_implemented" || data.Reports.Authority.Value != nil {
		t.Fatal("leaderboard/authority must stay unimplemented")
	}
}

func TestSemrushRankCacheOnlyGET(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	fake := &configuredDFS{result: services.DomainExplorerResult{
		Domain: "example.com", Source: "dataforseo", OrganicOK: true,
		Organic:   services.OrganicOverview{ETV: 900, Count: 40},
		FetchedAt: time.Now().UTC(),
	}}
	payload, _ := json.Marshal(fake.result)
	if err := seoRepo.SaveVendorDomainSnapshot(&models.VendorDomainSnapshot{
		Domain: "example.com", LocationCode: services.DataForSEOLocation, LanguageCode: services.DataForSEOLanguage,
		Source: "dataforseo", Payload: string(payload), FetchedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/semrush-rank", withUser(u.ID, h.SemrushRank))
	req := httptest.NewRequest(http.MethodGet, "/seo/semrush-rank?project_id="+itoa(p.ID)+"&domain=example.com", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("GET must not call vendor, calls=%d", fake.calls)
	}
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			SemrushRank struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"semrush_rank"`
			Overview struct {
				OrganicETV struct {
					Value *float64 `json:"value"`
				} `json:"organic_etv"`
			} `json:"overview"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available || data.Reports.Overview.OrganicETV.Value == nil || *data.Reports.Overview.OrganicETV.Value != 900 {
		t.Fatalf("got %+v", data)
	}
	if data.Reports.SemrushRank.Status != "not_implemented" || data.Reports.SemrushRank.Value != nil {
		t.Fatalf("must not label ETV as Semrush Rank %+v", data.Reports.SemrushRank)
	}
}

func TestSemrushRankFetchCountsCachedSearch(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	fake := &configuredDFS{result: services.DomainExplorerResult{
		Domain: "example.com", Source: "dataforseo", OrganicOK: true,
		Organic:   services.OrganicOverview{ETV: 900, Count: 40},
		FetchedAt: time.Now().UTC(),
	}}
	payload, _ := json.Marshal(fake.result)
	if err := seoRepo.SaveVendorDomainSnapshot(&models.VendorDomainSnapshot{
		Domain: "example.com", LocationCode: services.DataForSEOLocation, LanguageCode: services.DataForSEOLanguage,
		Source: "dataforseo", Payload: string(payload), FetchedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/semrush-rank", withUser(u.ID, h.SemrushRank))
	req := httptest.NewRequest(http.MethodGet, "/seo/semrush-rank?project_id="+itoa(p.ID)+"&domain=example.com&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("cached fetch must not call vendor, calls=%d", fake.calls)
	}
	used, err := seoRepo.CountDomainRankRequests(u.ID, startOfUTCDay())
	if err != nil {
		t.Fatal(err)
	}
	if used != 1 {
		t.Fatalf("used=%d want 1", used)
	}
}
