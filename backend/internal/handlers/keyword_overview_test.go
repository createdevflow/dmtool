package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/keywordoverview"
	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

func TestKeywordOverviewCacheMissDoesNotFetch(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	fake := &configuredDFS{}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/keyword-overview", withUser(u.ID, h.KeywordOverview))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-overview?project_id="+itoa(p.ID)+"&keyword=seo+tools", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["available"] != false || data["configured"] != true {
		t.Fatalf("got %+v", data)
	}
	if fake.overviewCalls != 0 || fake.relatedCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor, overview=%d related=%d", fake.overviewCalls, fake.relatedCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	ov, _ := reports["overview"].(map[string]any)
	pkd, _ := ov["pkd"].(map[string]any)
	if pkd["status"] != "not_implemented" || pkd["value"] != nil {
		t.Fatalf("pkd invented %+v", pkd)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["requests_per_day"].(float64) != 10 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestKeywordOverviewFetchUsesCacheAndCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(keywordoverview.Snapshot{
		Keyword:      "seo tools",
		Found:        true,
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		Metrics:      services.KeywordLabsMetrics{SearchVolume: 2200, CPC: 1.5, KD: 44, LabsIntent: "commercial"},
		FetchedAt:    time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorKeywordOverviewSnapshot(&models.VendorKeywordOverviewSnapshot{
		Keyword:      "seo tools",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		Source:       "dataforseo",
		Payload:      string(payload),
		FetchedAt:    time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	fake := &configuredDFS{}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/keyword-overview", withUser(u.ID, h.KeywordOverview))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-overview?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.overviewCalls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.overviewCalls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_today"].(float64) != 1 {
		t.Fatalf("used_today=%v", data["used_today"])
	}
	reports, _ := data["reports"].(map[string]any)
	ov, _ := reports["overview"].(map[string]any)
	vol, _ := ov["volume"].(map[string]any)
	if vol["status"] != "ok" || vol["value"].(float64) != 2200 {
		t.Fatalf("volume %+v", vol)
	}
	if ov["pkd"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("pkd %+v", ov["pkd"])
	}
}

func TestKeywordOverviewDailyCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 10; i++ {
		if err := seoRepo.InsertKeywordOverviewRequest(u.ID, "seo tools"); err != nil {
			t.Fatal(err)
		}
	}
	fake := &configuredDFS{labs: map[string]services.KeywordLabsMetrics{"seo tools": {SearchVolume: 1}}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/keyword-overview", withUser(u.ID, h.KeywordOverview))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-overview?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.overviewCalls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.overviewCalls)
	}
}
