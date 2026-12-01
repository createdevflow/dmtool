package organicrankings

import (
	"strconv"

	"backend/internal/services"
)

// Cell is one metric. Empty stays "empty"; we never invent a score.
type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

// Reports is the Semrush Organic Rankings payload.
type Reports struct {
	Overview        OverviewMetrics `json:"overview"`
	Trend           TrendReport     `json:"trend"`
	TopKeywords     []KeywordRow    `json:"top_keywords"`
	Positions       []KeywordRow    `json:"positions"`
	Intent          []IntentRow     `json:"intent"`
	PositionChanges ChangeSummary   `json:"position_changes"`
	Competitors     []CompetitorRow `json:"competitors"`
	CompetitiveMap  []MapPoint      `json:"competitive_map"`
	Topics          LockedSection   `json:"topics"`
	Subdomains      LockedSection   `json:"subdomains"`
	SERPFeatures    LockedSection   `json:"serp_features"`
	Branded         LockedSection   `json:"branded"`
	NonBranded      LockedSection   `json:"non_branded"`
	HistoricalTrend LockedSection   `json:"historical_trend"`
	LocationName    string          `json:"location_name"`
	LanguageCode    string          `json:"language_code"`
	Device          string          `json:"device"`
	Honesty         string          `json:"honesty"`
}

type OverviewMetrics struct {
	Keywords          Cell `json:"keywords"`
	Traffic           Cell `json:"traffic"`
	TrafficCost       Cell `json:"traffic_cost"`
	BrandedTraffic    Cell `json:"branded_traffic"`
	NonBrandedTraffic Cell `json:"non_branded_traffic"`
}

type TrendReport struct {
	Status  string        `json:"status"`
	Hint    string        `json:"hint"`
	Buckets []TrendBucket `json:"buckets"`
}

type TrendBucket struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
	Color string `json:"color"`
}

type KeywordRow struct {
	Keyword     string  `json:"keyword"`
	Volume      int     `json:"volume"`
	CPC         float64 `json:"cpc"`
	KD          int     `json:"kd"`
	Position    int     `json:"position"`
	Intent      string  `json:"intent"`
	URL         string  `json:"url,omitempty"`
	ETV         float64 `json:"etv,omitempty"`
	TrafficCost float64 `json:"traffic_cost,omitempty"`
}

type IntentRow struct {
	Intent string `json:"intent"`
	Count  int    `json:"count"`
}

type ChangeSummary struct {
	Status string `json:"status"`
	Hint   string `json:"hint,omitempty"`
	IsNew  int    `json:"is_new"`
	IsUp   int    `json:"is_up"`
	IsDown int    `json:"is_down"`
	IsLost int    `json:"is_lost"`
	OK     bool   `json:"ok"`
}

type CompetitorRow struct {
	Domain        string  `json:"domain"`
	Intersections int     `json:"intersections"`
	OrganicETV    float64 `json:"organic_etv"`
	OrganicCount  int     `json:"organic_count"`
	AvgPosition   float64 `json:"avg_position"`
}

type MapPoint struct {
	Domain string  `json:"domain"`
	ETV    float64 `json:"etv"`
	Count  int     `json:"count"`
	Self   bool    `json:"self"`
}

type LockedSection struct {
	Locked       bool   `json:"locked"`
	Status       string `json:"status"`
	Label        string `json:"label"`
	RequiredPlan string `json:"required_plan,omitempty"`
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func emptyCell() Cell {
	return Cell{Status: "empty"}
}

func numCell(v float64, hint string) Cell {
	x := v
	return Cell{Value: &x, Status: "ok", Hint: hint}
}

func locked(on bool, required string) LockedSection {
	if on {
		return LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"}
	}
	return LockedSection{Locked: true, Status: "locked", Label: "Upgrade to unlock", RequiredPlan: required}
}

// BuildReports maps a Domain Explorer snapshot onto Organic Rankings widgets.
func BuildReports(limits Limits, result services.DomainExplorerResult, available bool) Reports {
	out := Reports{
		Overview: OverviewMetrics{
			Keywords:          emptyCell(),
			Traffic:           emptyCell(),
			TrafficCost:       emptyCell(),
			BrandedTraffic:    notImplemented("Branded vs non-branded split is not computed."),
			NonBrandedTraffic: notImplemented("Branded vs non-branded split is not computed."),
		},
		Trend: TrendReport{
			Status:  "empty",
			Hint:    "Current DataForSEO Labs snapshot. Monthly history is not stored.",
			Buckets: []TrendBucket{},
		},
		TopKeywords:     []KeywordRow{},
		Positions:       []KeywordRow{},
		Intent:          []IntentRow{},
		PositionChanges: ChangeSummary{Status: "empty"},
		Competitors:     []CompetitorRow{},
		CompetitiveMap:  []MapPoint{},
		Topics:          locked(limits.Topics, "Pro+"),
		Subdomains:      LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		SERPFeatures:    LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		Branded:         LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		NonBranded:      LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		HistoricalTrend: locked(limits.Historical, "Pro+"),
		LocationName:    result.LocationName,
		LanguageCode:    result.LanguageCode,
		Device:          "desktop",
		Honesty:         DefaultHonesty(limits),
	}
	if out.LocationName == "" {
		out.LocationName = "United States"
	}
	if out.LanguageCode == "" {
		out.LanguageCode = "en"
	}
	if !available {
		return out
	}

	if result.OrganicOK {
		org := result.Organic
		out.Overview.Keywords = numCell(float64(org.Count), "Keywords in Google US top 100")
		out.Overview.Traffic = numCell(org.ETV, "Labs ETV / month · Google US · not GSC")
		out.Overview.TrafficCost = numCell(org.TrafficCost, "Labs estimated paid traffic cost / month")
		out.Trend.Status = "ok"
		out.Trend.Buckets = trendBuckets(org)
		if org.IsNew+org.IsUp+org.IsDown+org.IsLost > 0 {
			out.PositionChanges = ChangeSummary{
				Status: "ok",
				Hint:   "Counts from domain_rank_overview. Per-keyword previous position is not stored.",
				IsNew:  org.IsNew,
				IsUp:   org.IsUp,
				IsDown: org.IsDown,
				IsLost: org.IsLost,
				OK:     true,
			}
		}
	}

	if result.KeywordsOK {
		cap := limits.ResultsPerReport
		if cap <= 0 {
			cap = 10
		}
		for i, k := range result.Keywords {
			if i >= cap {
				break
			}
			row := KeywordRow{
				Keyword:     k.Keyword,
				Volume:      k.Volume,
				CPC:         k.CPC,
				KD:          k.KD,
				Position:    k.Position,
				Intent:      k.Intent,
				URL:         k.URL,
				ETV:         k.ETV,
				TrafficCost: k.TrafficCost,
			}
			out.Positions = append(out.Positions, row)
			if len(out.TopKeywords) < 5 {
				out.TopKeywords = append(out.TopKeywords, row)
			}
		}
		intentCounts := map[string]int{}
		order := []string{}
		for _, k := range result.Keywords {
			if k.Intent == "" {
				continue
			}
			if _, ok := intentCounts[k.Intent]; !ok {
				order = append(order, k.Intent)
			}
			intentCounts[k.Intent]++
		}
		for _, name := range order {
			out.Intent = append(out.Intent, IntentRow{Intent: name, Count: intentCounts[name]})
		}
	}

	if result.CompetitorsOK {
		if result.OrganicOK {
			out.CompetitiveMap = append(out.CompetitiveMap, MapPoint{
				Domain: result.Domain,
				ETV:    result.Organic.ETV,
				Count:  result.Organic.Count,
				Self:   true,
			})
		}
		for _, c := range result.Competitors {
			out.Competitors = append(out.Competitors, CompetitorRow{
				Domain:        c.Domain,
				Intersections: c.Intersections,
				OrganicETV:    c.OrganicETV,
				OrganicCount:  c.OrganicCount,
				AvgPosition:   c.AvgPosition,
			})
			out.CompetitiveMap = append(out.CompetitiveMap, MapPoint{
				Domain: c.Domain,
				ETV:    c.OrganicETV,
				Count:  c.OrganicCount,
			})
		}
	}

	return out
}

func trendBuckets(org services.OrganicOverview) []TrendBucket {
	top3 := org.Top3()
	out := []TrendBucket{
		{Key: "top3", Label: "Top 3", Count: top3, Color: "#f5c400"},
		{Key: "4-10", Label: "4-10", Count: org.Pos4To10, Color: "#6c5ce7"},
	}
	if org.FineBucketsOK() {
		out = append(out,
			TrendBucket{Key: "11-20", Label: "11-20", Count: org.Pos11To20, Color: "#3d7eff"},
			TrendBucket{Key: "21-50", Label: "21-50", Count: org.Mid21To50(), Color: "#1f4fd8"},
			TrendBucket{Key: "51-100", Label: "51-100", Count: org.Low51To100(), Color: "#163a8c"},
		)
		return out
	}
	rest := org.Count - top3 - org.Pos4To10
	if rest < 0 {
		rest = 0
	}
	if rest > 0 {
		out = append(out, TrendBucket{Key: "11+", Label: "11+", Count: rest, Color: "#3d7eff"})
	}
	return out
}

// DefaultHonesty is the always-visible source line.
func DefaultHonesty(limits Limits) string {
	return "Estimated from DataForSEO Labs Google United States desktop. Not Search Console. " +
		"Branded traffic, SERP Features history, Topics, Subdomains, and monthly keyword trend stay Not implemented. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) +
		" Organic Rankings searches per day."
}
