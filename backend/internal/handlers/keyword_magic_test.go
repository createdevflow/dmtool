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

func TestKeywordMagicCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/keyword-magic", withUser(u.ID, h.KeywordMagic))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-magic?project_id="+itoa(p.ID)+"&keyword=seo+tools", nil)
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
	if fake.magicCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor, magic=%d", fake.magicCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	pkd, _ := reports["pkd"].(map[string]any)
	if pkd["status"] != "not_implemented" || pkd["value"] != nil {
		t.Fatalf("pkd invented %+v", pkd)
	}
	rel, _ := reports["related_percent"].(map[string]any)
	if rel["status"] != "not_implemented" {
		t.Fatalf("related_percent %+v", rel)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["requests_per_day"].(float64) != 10 {
		t.Fatalf("limits %+v", limits)
	}
	if limits["seeds_per_hour"].(float64) != 10 || limits["export_csv"] != false {
		t.Fatalf("free hourly/export %+v", limits)
	}
	if data["used_hour"].(float64) != 0 {
		t.Fatalf("used_hour=%v", data["used_hour"])
	}
}

func TestKeywordMagicFetchUsesCacheAndCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.KeywordMagicResult{
		Seed:          "seo tools",
		Source:        "dataforseo",
		LocationCode:  services.DataForSEOLocation,
		LocationName:  services.DataForSEOLocationName,
		LanguageCode:  services.DataForSEOLanguage,
		SuggestionsOK: true,
		RelatedOK:     true,
		Suggestions: []services.MagicKeyword{
			{Keyword: "seo tools", SearchVolume: 12000, KD: 55, LabsIntent: "commercial", Source: "suggestion", MonthlySearches: []services.MonthlySearch{{Year: 2026, Month: 9, SearchVolume: 12000}}},
			{Keyword: "best seo tools", SearchVolume: 880, KD: 21, CPC: 1.1, Source: "suggestion"},
		},
		Related: []services.MagicKeyword{
			{Keyword: "keyword research", SearchVolume: 5400, KD: 48, Source: "related"},
		},
		FetchedAt: time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorKeywordMagicSnapshot(&models.VendorKeywordMagicSnapshot{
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
	r.GET("/seo/keyword-magic", withUser(u.ID, h.KeywordMagic))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-magic?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.magicCalls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.magicCalls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_today"].(float64) != 1 {
		t.Fatalf("used_today=%v", data["used_today"])
	}
	if data["used_hour"].(float64) != 1 {
		t.Fatalf("used_hour=%v", data["used_hour"])
	}
	reports, _ := data["reports"].(map[string]any)
	if reports["total_volume"].(float64) != 12000+880+5400 {
		t.Fatalf("total_volume %+v", reports["total_volume"])
	}
	if reports["pkd"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("pkd %+v", reports["pkd"])
	}
	rows, _ := reports["rows"].([]any)
	if len(rows) != 3 {
		t.Fatalf("rows=%d", len(rows))
	}
}

func TestKeywordMagicDailyCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 10; i++ {
		if err := seoRepo.InsertKeywordMagicRequest(u.ID, "seo tools"); err != nil {
			t.Fatal(err)
		}
	}
	fake := &configuredDFS{magicResult: services.KeywordMagicResult{SuggestionsOK: true}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/keyword-magic", withUser(u.ID, h.KeywordMagic))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-magic?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.magicCalls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.magicCalls)
	}
}
