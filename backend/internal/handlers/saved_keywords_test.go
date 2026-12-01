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

func TestSavedKeywordsCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/saved-keywords", withUser(u.ID, h.SavedKeywords))
	req := httptest.NewRequest(http.MethodGet, "/seo/saved-keywords?project_id="+itoa(p.ID)+"&keywords=seo+tools", nil)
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
	if fake.overviewCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor, overview=%d", fake.overviewCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	gen, _ := reports["generate_content"].(map[string]any)
	if gen["status"] != "not_implemented" {
		t.Fatalf("generate %+v", gen)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["refreshes_per_month"].(float64) != 0 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestSavedKeywordsFreeRefreshForbidden(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	list := &models.SavedKeywordList{UserID: u.ID, ProjectID: p.ID, Name: "seo tools", KeywordCount: 1}
	if err := seoRepo.SaveSavedKeywordList(list); err != nil {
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
	r.GET("/seo/saved-keywords", withUser(u.ID, h.SavedKeywords))
	req := httptest.NewRequest(http.MethodGet, "/seo/saved-keywords?project_id="+itoa(p.ID)+"&list_id="+itoa(list.ID)+"&refresh=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.overviewCalls != 0 {
		t.Fatalf("free refresh must not call vendor, calls=%d", fake.overviewCalls)
	}
}

func TestSavedKeywordsAdminAddUsesCacheAndCounts(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(keywordoverview.Snapshot{
		Keyword:      "seo tools",
		Found:        true,
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		Metrics:      services.KeywordLabsMetrics{SearchVolume: 12000, KD: 55, LabsIntent: "commercial", MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 9, SearchVolume: 12000}}},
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
	r.GET("/seo/saved-keywords", withAdmin(u.ID, h.SavedKeywords))
	req := httptest.NewRequest(http.MethodGet, "/seo/saved-keywords?project_id="+itoa(p.ID)+"&keywords=seo+tools&fetch=1", nil)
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
	if reports["total_volume"].(float64) != 12000 {
		t.Fatalf("total_volume %+v", reports["total_volume"])
	}
	if reports["generate_content"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("generate %+v", reports["generate_content"])
	}
	lists, _ := data["lists"].([]any)
	if len(lists) != 1 {
		t.Fatalf("lists=%d", len(lists))
	}
}
