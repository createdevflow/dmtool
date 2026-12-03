package handlers

import (
	"context"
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

type configuredDFS struct {
	result                  services.DomainExplorerResult
	aiResult                services.AIVisibilityResult
	gapResult               services.KeywordGapResult
	compareResult           services.DomainCompareResult
	contentResult           services.ContentGapResult
	citationResult          services.CitationGapResult
	backlinkResult          services.BacklinkGapResult
	backlinkExplorerResult  services.BacklinkExplorerResult
	backlinkAnalyticsResult services.BacklinkAnalyticsResult
	backlinkAnalyticsCalls  int
	visGapResult            services.AIVisibilityGapResult
	serpResults             []services.SERPKeywordResult
	labs                    map[string]services.KeywordLabsMetrics
	relatedResult           services.RelatedKeywordsResult
	magicResult             services.KeywordMagicResult
	topPagesResult          services.TopPagesResult
	err                     error
	calls                   int
	overviewCalls           int
	relatedCalls            int
	magicCalls              int
	topPagesCalls           int
	serpCalls               int
	ideasSERP               services.SERPKeywordResult
	ideasSERPCalls          int
	rankedList              []services.RankedKeyword
	rankedCalls             int
	promptResult            services.PromptResearchResult
	promptCalls             int
}

func (f *configuredDFS) Configured() bool { return true }
func (f *configuredDFS) FetchEstimatedTraffic(string) ([]models.Metric, error) {
	return nil, nil
}
func (f *configuredDFS) DomainExplorer(_ context.Context, _ string) (services.DomainExplorerResult, error) {
	f.calls++
	return f.result, f.err
}
func (f *configuredDFS) AIVisibility(_ context.Context, _ string) (services.AIVisibilityResult, error) {
	f.calls++
	return f.aiResult, f.err
}
func (f *configuredDFS) KeywordOverview(_ context.Context, _ []string) (map[string]services.KeywordLabsMetrics, error) {
	f.overviewCalls++
	if f.err != nil {
		return nil, f.err
	}
	if f.labs == nil {
		return map[string]services.KeywordLabsMetrics{}, nil
	}
	return f.labs, nil
}
func (f *configuredDFS) RelatedKeywords(_ context.Context, _ string) (services.RelatedKeywordsResult, error) {
	f.relatedCalls++
	if f.err != nil {
		return f.relatedResult, f.err
	}
	return f.relatedResult, nil
}
func (f *configuredDFS) KeywordMagic(_ context.Context, _ string, _ int) (services.KeywordMagicResult, error) {
	f.magicCalls++
	if f.err != nil {
		return f.magicResult, f.err
	}
	return f.magicResult, nil
}
func (f *configuredDFS) TopPages(_ context.Context, _ string, _ int) (services.TopPagesResult, error) {
	f.topPagesCalls++
	if f.err != nil {
		return f.topPagesResult, f.err
	}
	return f.topPagesResult, nil
}
func (f *configuredDFS) KeywordGap(_ context.Context, _, _ string) (services.KeywordGapResult, error) {
	f.calls++
	return f.gapResult, f.err
}
func (f *configuredDFS) DomainCompare(_ context.Context, _, _ string) (services.DomainCompareResult, error) {
	f.calls++
	return f.compareResult, f.err
}
func (f *configuredDFS) ContentGap(_ context.Context, _, _ string) (services.ContentGapResult, error) {
	f.calls++
	return f.contentResult, f.err
}
func (f *configuredDFS) CitationGap(_ context.Context, _, _ string) (services.CitationGapResult, error) {
	f.calls++
	return f.citationResult, f.err
}
func (f *configuredDFS) BacklinkGap(_ context.Context, _, _ string) (services.BacklinkGapResult, error) {
	f.calls++
	return f.backlinkResult, f.err
}
func (f *configuredDFS) BacklinkExplorer(_ context.Context, _ string) (services.BacklinkExplorerResult, error) {
	f.calls++
	return f.backlinkExplorerResult, f.err
}
func (f *configuredDFS) BacklinkAnalytics(_ context.Context, _ string, _ int, _, _ []string) (services.BacklinkAnalyticsResult, error) {
	f.calls++
	f.backlinkAnalyticsCalls++
	if f.err != nil {
		return services.BacklinkAnalyticsResult{}, f.err
	}
	return f.backlinkAnalyticsResult, nil
}
func (f *configuredDFS) AIVisibilityGap(_ context.Context, _, _ string) (services.AIVisibilityGapResult, error) {
	f.calls++
	return f.visGapResult, f.err
}
func (f *configuredDFS) OrganicSERP(_ context.Context, _, _ string, _ int, _ string, _, _ []string) ([]services.SERPKeywordResult, error) {
	f.serpCalls++
	if f.err != nil {
		return nil, f.err
	}
	if f.serpResults == nil {
		return []services.SERPKeywordResult{}, nil
	}
	return f.serpResults, nil
}
func (f *configuredDFS) ContentIdeasSERP(_ context.Context, _ string, _ string, _ int) (services.SERPKeywordResult, error) {
	f.ideasSERPCalls++
	if f.err != nil {
		return services.SERPKeywordResult{}, f.err
	}
	return f.ideasSERP, nil
}
func (f *configuredDFS) RankedKeywordList(_ context.Context, _ string, _ int) ([]services.RankedKeyword, error) {
	f.rankedCalls++
	if f.err != nil {
		return nil, f.err
	}
	if f.rankedList == nil {
		return []services.RankedKeyword{}, nil
	}
	return f.rankedList, nil
}
func (f *configuredDFS) PromptResearch(_ context.Context, _ string, _ int) (services.PromptResearchResult, error) {
	f.promptCalls++
	if f.err != nil {
		return f.promptResult, f.err
	}
	return f.promptResult, nil
}

func TestDomainExplorerUnconfigured(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		repository.NewSEORepository(database),
		repository.NewOAuthRepository(database),
		nil, nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/domain-explorer", withUser(u.ID, h.DomainExplorer))
	req := httptest.NewRequest(http.MethodGet, "/seo/domain-explorer?project_id="+itoa(p.ID)+"&domain=rival.com", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available  bool `json:"available"`
		Configured bool `json:"configured"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available || data.Configured {
		t.Fatalf("want unconfigured empty, got %+v", data)
	}
}

func TestDomainExplorerCacheMissDoesNotFetch(t *testing.T) {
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
	r.GET("/seo/domain-explorer", withUser(u.ID, h.DomainExplorer))
	req := httptest.NewRequest(http.MethodGet, "/seo/domain-explorer?project_id="+itoa(p.ID)+"&domain=rival.com", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Available  bool `json:"available"`
		Configured bool `json:"configured"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if data.Available || !data.Configured {
		t.Fatalf("got %+v", data)
	}
	if fake.calls != 0 {
		t.Fatalf("GET without fetch must not call vendor, calls=%d", fake.calls)
	}
}

func TestDomainExplorerServesCacheWithoutVendorCall(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.DomainExplorerResult{
		Domain:       "example.com",
		Source:       "dataforseo",
		LocationCode: services.DataForSEOLocation,
		LanguageCode: services.DataForSEOLanguage,
		OrganicOK:    true,
		Organic:      services.OrganicOverview{ETV: 50, Count: 3},
		BacklinksOK:  true,
		Backlinks:    services.BacklinkOverview{Backlinks: 7, ReferringDomains: 2, Rank: 10},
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

	fake := &configuredDFS{result: services.DomainExplorerResult{}}
	h := NewSEOHandler(
		repository.NewProjectRepository(database),
		seoRepo,
		repository.NewOAuthRepository(database),
		fake,
		nil, nil, nil,
	)
	r := gin.New()
	r.GET("/seo/domain-explorer", withUser(u.ID, h.DomainExplorer))
	req := httptest.NewRequest(http.MethodGet, "/seo/domain-explorer?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var data struct {
		Available bool `json:"available"`
		Cached    bool `json:"cached"`
		Organic   struct {
			ETV float64 `json:"etv"`
		} `json:"organic"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available || !data.Cached || data.Organic.ETV != 50 {
		t.Fatalf("got %+v", data)
	}
	if fake.calls != 0 {
		t.Fatalf("vendor calls=%d want 0 on fresh cache", fake.calls)
	}
}

func TestBacklinksUsesCachedVendorSnapshot(t *testing.T) {
	database := honestyDB(t)
	u, p := honestyUserProject(t, database)
	seoRepo := repository.NewSEORepository(database)
	payload, _ := json.Marshal(services.BacklinkAnalyticsResult{
		Domain:    "example.com",
		Source:    "dataforseo",
		SummaryOK: true,
		Audit:     services.BacklinkAudit{Backlinks: 7, ReferringDomains: 2, Rank: 10},
		FetchedAt: time.Now().UTC(),
	})
	if err := seoRepo.SaveVendorBacklinkAnalyticsSnapshot(&models.VendorBacklinkAnalyticsSnapshot{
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
	r.GET("/seo/backlinks", withUser(u.ID, h.Backlinks))
	req := httptest.NewRequest(http.MethodGet, "/seo/backlinks?project_id="+itoa(p.ID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var data struct {
		Available bool `json:"available"`
		Reports   struct {
			Overview struct {
				Backlinks struct {
					Value *float64 `json:"value"`
				} `json:"backlinks"`
				ReferringDomains struct {
					Value *float64 `json:"value"`
				} `json:"referring_domains"`
			} `json:"overview"`
			Authority struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"authority_score"`
			MozDA struct {
				Status string   `json:"status"`
				Value  *float64 `json:"value"`
			} `json:"moz_da"`
		} `json:"reports"`
	}
	if err := json.Unmarshal(decodeData(t, w.Body.Bytes()), &data); err != nil {
		t.Fatal(err)
	}
	if !data.Available || data.Reports.Overview.Backlinks.Value == nil || *data.Reports.Overview.Backlinks.Value != 7 {
		t.Fatalf("got %+v", data)
	}
	if data.Reports.Overview.ReferringDomains.Value == nil || *data.Reports.Overview.ReferringDomains.Value != 2 {
		t.Fatalf("referring %+v", data.Reports.Overview.ReferringDomains)
	}
	if data.Reports.Authority.Status != "not_implemented" || data.Reports.Authority.Value != nil {
		t.Fatal("must not invent Authority Score")
	}
	if data.Reports.MozDA.Status != "not_implemented" || data.Reports.MozDA.Value != nil {
		t.Fatal("must not map DataForSEO rank to Moz DA")
	}
	if fake.calls != 0 {
		t.Fatalf("backlinks GET must not call vendor, calls=%d", fake.calls)
	}
}
