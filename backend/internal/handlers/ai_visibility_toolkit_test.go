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

func TestPromptResearchCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/prompt-research", withUser(u.ID, h.PromptResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/prompt-research?project_id="+itoa(p.ID)+"&keyword=seo+tools", nil)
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
	if fake.promptCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor, calls=%d", fake.promptCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	diff, _ := reports["topic_difficulty"].(map[string]any)
	if diff["status"] != "not_implemented" || diff["value"] != nil {
		t.Fatalf("topic difficulty invented %+v", diff)
	}
	intent, _ := reports["intent"].(map[string]any)
	if intent["status"] != "not_implemented" {
		t.Fatalf("intent %+v", intent)
	}
}

func TestPromptResearchFetchUsesCacheAndCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.PromptResearchResult{
		Seed:         "seo tools",
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LocationName: services.DataForSEOLocationName,
		LanguageCode: services.DataForSEOLanguage,
		VolumeOK:     true,
		Volume:       1200,
		Monthly:      []services.AIMonthlySearch{{Year: 2026, Month: 5, AISearchVolume: 1200}},
		MentionsOK:   true,
		Mentions: services.LLMMetrics{
			Brands:  []services.LLMBrand{{Title: "Acme", Mentions: 4}},
			Sources: []services.LLMSourceDomain{{Domain: "rival.com", Mentions: 3}},
		},
		RelatedOK: true,
		Related:   []services.RelatedKeyword{{Keyword: "best seo tools", SearchVolume: 80, KD: 12}},
		FetchedAt: time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorPromptResearchSnapshot(&models.VendorPromptResearchSnapshot{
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
	r.GET("/seo/prompt-research", withUser(u.ID, h.PromptResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/prompt-research?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.promptCalls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.promptCalls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_today"].(float64) != 1 {
		t.Fatalf("used_today=%v", data["used_today"])
	}
	reports, _ := data["reports"].(map[string]any)
	vol, _ := reports["topic_volume"].(map[string]any)
	if vol["status"] != "ok" || vol["value"].(float64) != 1200 {
		t.Fatalf("volume %+v", vol)
	}
	if reports["topic_difficulty"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("difficulty %+v", reports["topic_difficulty"])
	}
}

func TestPromptResearchDailyCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 10; i++ {
		if err := seoRepo.InsertPromptResearchRequest(u.ID, "seo tools"); err != nil {
			t.Fatal(err)
		}
	}
	fake := &configuredDFS{promptResult: services.PromptResearchResult{VolumeOK: true, Volume: 1}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/prompt-research", withUser(u.ID, h.PromptResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/prompt-research?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.promptCalls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.promptCalls)
	}
}

func TestBrandPerformanceDoesNotInventSOV(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.AIVisibilityResult{
		Domain:       "example.com",
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		MentionsOK:   true,
		Mentions:     services.LLMMetrics{Mentions: 26, Sources: []services.LLMSourceDomain{}, Brands: []services.LLMBrand{}},
		CitationsOK:  true,
		Citations: services.LLMMetrics{
			Mentions: 9,
			Sources:  []services.LLMSourceDomain{{Domain: "news.com", Mentions: 4, AISearchVolume: 10}},
			Brands:   []services.LLMBrand{},
		},
		FetchedAt: time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorAIVisibilitySnapshot(&models.VendorAIVisibilitySnapshot{
		Domain:       "example.com",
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
	r.GET("/seo/brand-performance", withUser(u.ID, h.BrandPerformance))
	req := httptest.NewRequest(http.MethodGet, "/seo/brand-performance?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("GET without fetch must not call vendor, calls=%d", fake.calls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	reports, _ := data["reports"].(map[string]any)
	if reports["share_of_voice"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("sov %+v", reports["share_of_voice"])
	}
	if reports["sentiment"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("sentiment %+v", reports["sentiment"])
	}
	if reports["perception"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("perception %+v", reports["perception"])
	}
	if reports["questions"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("questions %+v", reports["questions"])
	}
	mentions, _ := reports["mentions"].(map[string]any)
	if mentions["value"].(float64) != 26 {
		t.Fatalf("mentions %+v", mentions)
	}
}

func TestBrandPerformanceFetchCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.AIVisibilityResult{
		Domain:       "example.com",
		MentionsOK:   true,
		Mentions:     services.LLMMetrics{Mentions: 4, Sources: []services.LLMSourceDomain{}, Brands: []services.LLMBrand{}},
		FetchedAt:    time.Now().UTC(),
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		Source:       "dataforseo",
	})
	if err := seoRepo.SaveVendorAIVisibilitySnapshot(&models.VendorAIVisibilitySnapshot{
		Domain:       "example.com",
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
	r.GET("/seo/brand-performance", withUser(u.ID, h.BrandPerformance))
	req := httptest.NewRequest(http.MethodGet, "/seo/brand-performance?project_id="+itoa(p.ID)+"&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.calls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_today"].(float64) != 1 {
		t.Fatalf("used_today=%v", data["used_today"])
	}
}
