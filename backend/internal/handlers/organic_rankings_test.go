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

func TestOrganicRankingsCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/organic-rankings", withUser(u.ID, h.OrganicRankings))
	req := httptest.NewRequest(http.MethodGet, "/seo/organic-rankings?project_id="+itoa(p.ID)+"&domain=rival.com", nil)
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
	if fake.calls != 0 {
		t.Fatalf("GET without fetch must not call vendor, calls=%d", fake.calls)
	}
	reports, _ := data["reports"].(map[string]any)
	ov, _ := reports["overview"].(map[string]any)
	branded, _ := ov["branded_traffic"].(map[string]any)
	if branded["status"] != "not_implemented" || branded["value"] != nil {
		t.Fatalf("branded invented %+v", branded)
	}
	limits, _ := data["limits"].(map[string]any)
	if limits["plan_label"] != "Free" || limits["requests_per_day"].(float64) != 10 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestOrganicRankingsFetchUsesCacheAndCountsRequest(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.DomainExplorerResult{
		Domain:       "example.com",
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		OrganicOK:    true,
		Organic:      services.OrganicOverview{ETV: 50, Count: 3, TrafficCost: 12, Pos1: 1, Pos2To3: 2},
		KeywordsOK:   true,
		Keywords:     []services.RankedKeyword{{Keyword: "buy widgets", Volume: 100, Position: 2, Intent: "transactional"}},
		FetchedAt:    time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorDomainSnapshot(&models.VendorDomainSnapshot{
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
	r.GET("/seo/organic-rankings", withUser(u.ID, h.OrganicRankings))
	req := httptest.NewRequest(http.MethodGet, "/seo/organic-rankings?project_id="+itoa(p.ID)+"&domain=example.com&fetch=1", nil)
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
	reports, _ := data["reports"].(map[string]any)
	ov, _ := reports["overview"].(map[string]any)
	traffic, _ := ov["traffic"].(map[string]any)
	if traffic["status"] != "ok" || traffic["value"].(float64) != 50 {
		t.Fatalf("traffic %+v", traffic)
	}
	if ov["branded_traffic"].(map[string]any)["status"] != "not_implemented" {
		t.Fatalf("branded %+v", ov["branded_traffic"])
	}
}

func TestOrganicRankingsDailyCap(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	for i := 0; i < 10; i++ {
		if err := seoRepo.InsertOrganicRankingsRequest(u.ID, "example.com"); err != nil {
			t.Fatal(err)
		}
	}
	fake := &configuredDFS{result: services.DomainExplorerResult{Domain: "example.com", OrganicOK: true, Organic: services.OrganicOverview{ETV: 1}}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/organic-rankings", withUser(u.ID, h.OrganicRankings))
	req := httptest.NewRequest(http.MethodGet, "/seo/organic-rankings?project_id="+itoa(p.ID)+"&domain=example.com&fetch=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s want 403", w.Code, w.Body.String())
	}
	if fake.calls != 0 {
		t.Fatalf("over cap must not call vendor, calls=%d", fake.calls)
	}
}
