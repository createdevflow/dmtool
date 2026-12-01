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

func TestTopPagesCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/top-pages", withUser(u.ID, h.TopPages))
	req := httptest.NewRequest(http.MethodGet, "/seo/top-pages?project_id="+itoa(p.ID)+"&domain=rival.com", nil)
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
	if fake.topPagesCalls != 0 {
		t.Fatalf("GET without fetch must not call vendor, calls=%d", fake.topPagesCalls)
	}
	reports, _ := data["reports"].(map[string]any)
	ov, _ := reports["overview"].(map[string]any)
	cited, _ := ov["cited_pages"].(map[string]any)
	if cited["status"] != "not_implemented" || cited["value"] != nil {
		t.Fatalf("cited invented %+v", cited)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["requests_per_day"].(float64) != 10 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestTopPagesFetchUsesCacheAndCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.TopPagesResult{
		Domain:       "example.com",
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		PagesOK:      true,
		TotalCount:   12,
		Pages:        []services.TopPage{{URL: "https://example.com/buy", ETV: 1200, Keywords: 8}},
		FetchedAt:    time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorTopPagesSnapshot(&models.VendorTopPagesSnapshot{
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
	r.GET("/seo/top-pages", withUser(u.ID, h.TopPages))
	req := httptest.NewRequest(http.MethodGet, "/seo/top-pages?project_id="+itoa(p.ID)+"&domain=example.com&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if fake.topPagesCalls != 0 {
		t.Fatalf("warm cache must not call vendor, calls=%d", fake.topPagesCalls)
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
	traffic, _ := ov["traffic"].(map[string]any)
	if traffic["status"] != "ok" || traffic["value"].(float64) != 1200 {
		t.Fatalf("traffic %+v", traffic)
	}
	if ov["cited_pages"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("cited %+v", ov["cited_pages"])
	}
}

func TestTopPagesDailyCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 10; i++ {
		if err := seoRepo.InsertTopPagesRequest(u.ID, "example.com"); err != nil {
			t.Fatal(err)
		}
	}
	fake := &configuredDFS{topPagesResult: services.TopPagesResult{Domain: "example.com", PagesOK: true, Pages: []services.TopPage{{URL: "https://example.com/", ETV: 1}}}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/top-pages", withUser(u.ID, h.TopPages))
	req := httptest.NewRequest(http.MethodGet, "/seo/top-pages?project_id="+itoa(p.ID)+"&domain=example.com&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.topPagesCalls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.topPagesCalls)
	}
}
