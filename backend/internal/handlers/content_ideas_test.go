package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backend/internal/contentideas"
	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

type stubOpenAI struct {
	out   string
	err   error
	calls int
}

func (s *stubOpenAI) GenerateInsights(context.Context, *models.Project, []models.Metric) ([]models.Insight, error) {
	return nil, nil
}
func (s *stubOpenAI) GenerateContent(context.Context, string, string, string) ([]services.ContentVariant, error) {
	return nil, nil
}
func (s *stubOpenAI) RewriteText(context.Context, string, string, int) (string, error) {
	s.calls++
	return s.out, s.err
}

func TestTopicResearchCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/topic-research", withUser(u.ID, h.TopicResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/topic-research?project_id="+itoa(p.ID)+"&keyword=seo+tools", nil)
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
	if fake.magicCalls != 0 || fake.ideasSERPCalls != 0 || fake.rankedCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor magic=%d serp=%d ranked=%d", fake.magicCalls, fake.ideasSERPCalls, fake.rankedCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	eff, _ := reports["topic_efficiency"].(map[string]any)
	if eff["status"] != "not_implemented" || eff["value"] != nil {
		t.Fatalf("efficiency invented %+v", eff)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["searches_lifetime"].(float64) != 2 || limits["export_csv"] != false {
		t.Fatalf("limits %+v", limits)
	}
}

func TestTopicResearchFetchUsesCacheAndCountsLifetime(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(contentideas.TopicVendor{
		Seed: "seo tools",
		Magic: services.KeywordMagicResult{
			Seed:          "seo tools",
			SuggestionsOK: true,
			RelatedOK:     true,
			LocationName:  "United States",
			LanguageCode:  "en",
			Suggestions: []services.MagicKeyword{
				{Keyword: "best seo tools", SearchVolume: 880, KD: 21, Source: "suggestion"},
				{Keyword: "how to use seo tools", SearchVolume: 200, KD: 12, Source: "suggestion"},
			},
		},
		Headlines: []contentideas.Headline{{Title: "SEO tools list", URL: "https://ex.com", Domain: "ex.com", Position: 1}},
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err := seoRepo.SaveVendorTopicResearchSnapshot(&models.VendorTopicResearchSnapshot{
		Keyword:      "seo tools",
		Competitor:   "",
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
	r.GET("/seo/topic-research", withUser(u.ID, h.TopicResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/topic-research?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.magicCalls != 0 || fake.ideasSERPCalls != 0 {
		t.Fatalf("warm cache must not call vendor magic=%d serp=%d", fake.magicCalls, fake.ideasSERPCalls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_lifetime"].(float64) != 1 {
		t.Fatalf("used_lifetime=%v", data["used_lifetime"])
	}
	reports, _ := data["reports"].(map[string]any)
	if reports["topic_efficiency"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("efficiency %+v", reports["topic_efficiency"])
	}
	heads, _ := reports["headlines"].([]any)
	if len(heads) != 1 {
		t.Fatalf("headlines=%d", len(heads))
	}
}

func TestTopicResearchLifetimeCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 2; i++ {
		if err := seoRepo.InsertTopicResearchRequest(u.ID, "seo tools", ""); err != nil {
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
	r.GET("/seo/topic-research", withUser(u.ID, h.TopicResearch))
	req := httptest.NewRequest(http.MethodGet, "/seo/topic-research?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.magicCalls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.magicCalls)
	}
}

func TestContentTemplateCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/content-template", withUser(u.ID, h.ContentTemplate))
	req := httptest.NewRequest(http.MethodGet, "/seo/content-template?project_id="+itoa(p.ID)+"&keywords=seo+tools", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if fake.ideasSERPCalls != 0 || fake.relatedCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor serp=%d related=%d", fake.ideasSERPCalls, fake.relatedCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	bl, _ := reports["backlink_domains"].(map[string]any)
	if bl["status"] != "not_implemented" {
		t.Fatalf("backlink_domains invented %+v", bl)
	}
}

func TestContentTemplateFetchCountsUnits(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(contentideas.TemplateVendor{
		Keywords:  []string{"seo tools"},
		Device:    "desktop",
		RelatedOK: true,
		RivalsOK:  true,
		Rivals:    []contentideas.RivalPage{{Position: 1, Title: "Guide", URL: "https://ex.com", Domain: "ex.com"}},
		Related:   []services.MagicKeyword{{Keyword: "keyword research", SearchVolume: 5400, KD: 48, Source: "related"}},
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err := seoRepo.SaveVendorContentTemplateSnapshot(&models.VendorContentTemplateSnapshot{
		KeywordKey:   "seo tools",
		Device:       "desktop",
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
	r.GET("/seo/content-template", withUser(u.ID, h.ContentTemplate))
	req := httptest.NewRequest(http.MethodGet, "/seo/content-template?project_id="+itoa(p.ID)+"&keywords=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.ideasSERPCalls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.ideasSERPCalls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_templates"].(float64) != 1 {
		t.Fatalf("used_templates=%v", data["used_templates"])
	}
	if data["used_units"].(float64) != 1 {
		t.Fatalf("used_units=%v", data["used_units"])
	}
	reports, _ := data["reports"].(map[string]any)
	if reports["backlink_domains"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("backlinks %+v", reports["backlink_domains"])
	}
}

func TestSWAGetScoresWithoutInventingOriginality(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		&configuredDFS{}, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/seo-writing-assistant", withUser(u.ID, h.SEOWritingAssistant))
	req := httptest.NewRequest(http.MethodGet, "/seo/seo-writing-assistant?project_id="+itoa(p.ID)+"&keywords=seo+tools", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	score, _ := data["score"].(map[string]any)
	orig, _ := score["originality"].(map[string]any)
	if orig["status"] != "not_implemented" {
		t.Fatalf("originality %+v", orig)
	}
	addons, _ := data["addons"].(map[string]any)
	if addons["status"] != "not_implemented" {
		t.Fatalf("addons %+v", addons)
	}
	if data["openai"] != false {
		t.Fatalf("openai flag %+v", data["openai"])
	}
}

func TestSWACreateCountsDocumentAndCaps(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		&configuredDFS{}, nil, nil, nil,
	)
	r := gin.New()
	r.POST("/seo/seo-writing-assistant", withUser(u.ID, h.SaveSWADocument))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"title":"Draft 1","body":"Hello world.","keywords":"seo tools"}`)
	req := httptest.NewRequest(http.MethodPost, "/seo/seo-writing-assistant", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["used_docs"].(float64) != 1 {
		t.Fatalf("used_docs=%v", data["used_docs"])
	}
	if err := seoRepo.SaveSWADocument(&models.SWADocument{UserID: u.ID, ProjectID: p.ID, Title: "Draft 2"}); err != nil {
		t.Fatal(err)
	}
	req2 := httptest.NewRequest(http.MethodPost, "/seo/seo-writing-assistant", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w2.Code, w2.Body.String())
	}
}

func TestSWAAIWithoutOpenAIDoesNotBill(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		&configuredDFS{}, nil, nil, nil,
	)
	r := gin.New()
	r.POST("/seo/seo-writing-assistant/ai", withUser(u.ID, h.SWARewrite))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"action":"rephrase","text":"SEO tools help writers."}`)
	req := httptest.NewRequest(http.MethodPost, "/seo/seo-writing-assistant/ai", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["configured"] != false || data["billed"].(float64) != 0 {
		t.Fatalf("should not bill without openai %+v", data)
	}
	used, _ := seoRepo.SumSWAWords(u.ID, nil)
	if used != 0 {
		t.Fatalf("billed rows=%d", used)
	}
}

func TestSWAAIWithStubBillsWords(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		&configuredDFS{}, nil, nil, nil,
	)
	stub := &stubOpenAI{out: "Rewritten SEO tools help writers rank."}
	h.SetOpenAI(stub)
	r := gin.New()
	r.POST("/seo/seo-writing-assistant/ai", withUser(u.ID, h.SWARewrite))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"action":"rephrase","text":"SEO tools help writers."}`)
	req := httptest.NewRequest(http.MethodPost, "/seo/seo-writing-assistant/ai", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if stub.calls != 1 {
		t.Fatalf("calls=%d", stub.calls)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["available"] != true || data["billed"].(float64) < 1 {
		t.Fatalf("expected billed rewrite %+v", data)
	}
	used, _ := seoRepo.SumSWAWords(u.ID, nil)
	if used < 1 {
		t.Fatalf("used words=%d", used)
	}
}
