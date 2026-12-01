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

func withAdmin(userID uint, h gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Set("user_role", models.RoleAdmin)
		h(c)
	}
}

func TestKeywordStrategyCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/keyword-strategy", withUser(u.ID, h.KeywordStrategy))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-strategy?project_id="+itoa(p.ID)+"&seeds=seo+tools", nil)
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
	gen, _ := reports["generate_content"].(map[string]any)
	if gen["status"] != "not_implemented" {
		t.Fatalf("generate %+v", gen)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["actions_per_month"].(float64) != 0 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestKeywordStrategyFreeCreateForbidden(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	fake := &configuredDFS{magicResult: services.KeywordMagicResult{SuggestionsOK: true}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/keyword-strategy", withUser(u.ID, h.KeywordStrategy))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-strategy?project_id="+itoa(p.ID)+"&seeds=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.magicCalls != 0 {
		t.Fatalf("free Create must not call vendor, calls=%d", fake.magicCalls)
	}
}

func TestKeywordStrategyAdminCreateUsesCacheAndCountsAction(t *testing.T) {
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
			{Keyword: "best seo tools", SearchVolume: 880, KD: 21, Source: "suggestion"},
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
	r.GET("/seo/keyword-strategy", withAdmin(u.ID, h.KeywordStrategy))
	req := httptest.NewRequest(http.MethodGet, "/seo/keyword-strategy?project_id="+itoa(p.ID)+"&seeds=seo+tools&fetch=1", nil)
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
	if data["used_month"].(float64) != 1 {
		t.Fatalf("used_month=%v", data["used_month"])
	}
	reports, _ := data["reports"].(map[string]any)
	if reports["total_volume"].(float64) != 12000+880 {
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
