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

func TestTopicFinderCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/content/topic-finder", withUser(u.ID, h.ContentTopicFinder))
	req := httptest.NewRequest(http.MethodGet, "/content/topic-finder?project_id="+itoa(p.ID)+"&keyword=project+management", nil)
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
	if fake.relatedCalls != 0 || fake.ideasSERPCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor related=%d serp=%d", fake.relatedCalls, fake.ideasSERPCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	rot, _ := reports["rotation"].(map[string]any)
	if rot["status"] != "not_implemented" || rot["value"] != nil {
		t.Fatalf("rotation invented %+v", rot)
	}
}

func TestTopicFinderFetchUsesCacheAndCounts(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(map[string]any{
		"seed":       "project management",
		"related_ok": true,
		"related":    []services.RelatedKeyword{{Keyword: "agile project management", SearchVolume: 800, KD: 30}},
		"serp_ok":    true,
		"items":      []services.SERPItem{{Type: "organic", RankAbsolute: 1, Title: "Agile project management", Domain: "a.com", URL: "https://a.com"}},
		"fetched_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err := seoRepo.SaveVendorContentToolkitSnapshot(&models.VendorContentToolkitSnapshot{
		Kind:         "topic_finder",
		Keyword:      "project management",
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
	r.GET("/content/topic-finder", withUser(u.ID, h.ContentTopicFinder))
	req := httptest.NewRequest(http.MethodGet, "/content/topic-finder?project_id="+itoa(p.ID)+"&keyword=project+management&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.relatedCalls != 0 {
		t.Fatalf("warm cache should not hit vendor, calls=%d", fake.relatedCalls)
	}
	used, err := seoRepo.CountContentToolkitRequests(u.ID, startOfUTCDay())
	if err != nil || used != 1 {
		t.Fatalf("used=%d err=%v", used, err)
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data["available"] != true || data["cached"] != true {
		t.Fatalf("got %+v", data)
	}
}

func TestSEOBriefDoesNotInventWordCount(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	fake := &configuredDFS{
		relatedResult: services.RelatedKeywordsResult{
			RelatedOK: true,
			Related:   []services.RelatedKeyword{{Keyword: "best seo tools", SearchVolume: 80, KD: 12}},
		},
		ideasSERP: services.SERPKeywordResult{
			OK:    true,
			Items: []services.SERPItem{{Type: "organic", RankAbsolute: 1, Title: "SEO tools 2026", Domain: "a.com", URL: "https://a.com"}},
		},
	}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/content/seo-brief", withUser(u.ID, h.ContentSEOBrief))
	req := httptest.NewRequest(http.MethodGet, "/content/seo-brief?project_id="+itoa(p.ID)+"&keyword=seo+tools&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data map[string]any
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	reports, _ := data["reports"].(map[string]any)
	wc, _ := reports["word_count"].(map[string]any)
	if wc["status"] != "not_implemented" || wc["value"] != nil {
		t.Fatalf("word count invented %+v", wc)
	}
	meta, _ := reports["meta"].(map[string]any)
	if meta["status"] != "not_implemented" {
		t.Fatalf("meta %+v", meta)
	}
}

func TestOptimizerDoesNotInventContentScore(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.POST("/content/optimizer", withUser(u.ID, h.ContentOptimizer))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"title":"SEO tools","body":"SEO tools help writers. SEO tools track ranks.","keywords":["seo tools"]}`)
	req := httptest.NewRequest(http.MethodPost, "/content/optimizer", bytes.NewReader(body))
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
	reports, _ := data["reports"].(map[string]any)
	score, _ := reports["content_score"].(map[string]any)
	if score["status"] != "not_implemented" || score["value"] != nil {
		t.Fatalf("content score invented %+v", score)
	}
}

func TestAIArticleWithoutLLMDoesNotInventDraft(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.POST("/content/ai-article", withUser(u.ID, h.ContentAIArticle))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"keyword":"seo tools"}`)
	req := httptest.NewRequest(http.MethodPost, "/content/ai-article", bytes.NewReader(body))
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
	if data["locked"] != true || data["available"] != false {
		t.Fatalf("expected locked empty %+v", data)
	}
	used, _ := seoRepo.CountContentToolkitRequests(u.ID, startOfUTCDay())
	if used != 0 {
		t.Fatalf("must not bill without LLM used=%d", used)
	}
}

func TestAIArticleWithStubStoresDraft(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	h.SetOpenAI(&stubOpenAI{out: "SEO tools help teams research keywords without inventing ranks."})
	r := gin.New()
	r.POST("/content/ai-article", withUser(u.ID, h.ContentAIArticle))
	body := []byte(`{"project_id":` + itoa(p.ID) + `,"keyword":"seo tools"}`)
	req := httptest.NewRequest(http.MethodPost, "/content/ai-article", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	used, _ := seoRepo.CountContentToolkitRequests(u.ID, startOfUTCDay())
	if used != 1 {
		t.Fatalf("used=%d", used)
	}
	drafts, err := seoRepo.ListContentToolkitDrafts(u.ID, p.ID, 10)
	if err != nil || len(drafts) != 1 {
		t.Fatalf("drafts=%d err=%v", len(drafts), err)
	}
}
