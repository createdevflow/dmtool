package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const contentIdeasSERPDepth = 10

// ContentIdeasSERP returns Google organic results for one keyword at a small depth.
// Used by Topic Research headlines and SEO Content Template rivals. Never writes metrics.
func (s *dataForSEO) ContentIdeasSERP(ctx context.Context, keyword, device string, depth int) (SERPKeywordResult, error) {
	out := SERPKeywordResult{Keyword: strings.ToLower(strings.TrimSpace(keyword)), Items: []SERPItem{}, Competitors: []SERPRank{}, Cannibalizing: []SERPRank{}, SERPFeatures: []string{}}
	if !s.Configured() {
		return out, ErrDataForSEONotConfigured
	}
	cleaned := uniqueKeywordList([]string{keyword}, 1)
	if len(cleaned) == 0 {
		return out, fmt.Errorf("invalid keyword")
	}
	out.Keyword = cleaned[0]
	if depth <= 0 || depth > contentIdeasSERPDepth {
		depth = contentIdeasSERPDepth
	}
	dev := strings.ToLower(strings.TrimSpace(device))
	if dev != "mobile" {
		dev = "desktop"
	}
	rawTasks, err := s.postLiveBatch(ctx, "/v3/serp/google/organic/live/regular", []map[string]any{{
		"keyword":       out.Keyword,
		"location_code": DataForSEOLocation,
		"language_code": DataForSEOLanguage,
		"device":        dev,
		"os":            "windows",
		"depth":         depth,
	}})
	if err != nil {
		return out, err
	}
	if len(rawTasks) == 0 {
		return out, nil
	}
	items, features, ferr := parseSERPItems(rawTasks[0])
	if ferr != nil {
		out.Error = ferr.Error()
		return out, nil
	}
	out.OK = true
	out.Items = items
	out.SERPFeatures = features
	return out, nil
}

// RankedKeywordList returns Labs organic keywords a domain ranks for.
func (s *dataForSEO) RankedKeywordList(ctx context.Context, domain string, limit int) ([]RankedKeyword, error) {
	if !s.Configured() {
		return nil, ErrDataForSEONotConfigured
	}
	host := NormalizeDomain(domain)
	if host == "" {
		return []RankedKeyword{}, nil
	}
	if limit <= 0 {
		limit = rankedKeywordLimit
	}
	if limit > 50 {
		limit = 50
	}
	raw, err := s.postLive(ctx, "/v3/dataforseo_labs/google/ranked_keywords/live", map[string]any{
		"target":        host,
		"location_code": DataForSEOLocation,
		"language_code": DataForSEOLanguage,
		"limit":         limit,
		"item_types":    []string{"organic"},
		"order_by":      []string{"keyword_data.keyword_info.search_volume,desc"},
	})
	if err != nil {
		return nil, err
	}
	var wrap []struct {
		Items []rankedKeywordRow `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}
	out := []RankedKeyword{}
	if len(wrap) == 0 {
		return out, nil
	}
	for _, item := range wrap[0].Items {
		kw := strings.TrimSpace(item.KeywordData.Keyword)
		if kw == "" {
			continue
		}
		out = append(out, RankedKeyword{
			Keyword:  kw,
			Volume:   item.KeywordData.KeywordInfo.SearchVolume,
			CPC:      item.KeywordData.KeywordInfo.CPC,
			KD:       item.KeywordData.KeywordProperties.KeywordDifficulty,
			Position: item.RankedSerpElement.SerpItem.RankGroup,
			Intent:   GuessSearchIntent(kw),
			URL:      item.RankedSerpElement.SerpItem.URL,
		})
	}
	return out, nil
}
