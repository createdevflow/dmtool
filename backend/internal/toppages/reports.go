package toppages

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

// Reports is the Semrush Top Pages payload.
type Reports struct {
	Overview         OverviewMetrics `json:"overview"`
	Trend            TrendReport     `json:"trend"`
	Pages            []PageRow       `json:"pages"`
	TrafficDiff      LockedSection   `json:"traffic_diff"`
	MainKeyword      LockedSection   `json:"main_keyword"`
	ReferringDomains LockedSection   `json:"referring_domains"`
	LLMPrompts       LockedSection   `json:"llm_prompts"`
	SearchIntent     LockedSection   `json:"search_intent"`
	AIOverviews      LockedSection   `json:"ai_overviews"`
	AIMode           LockedSection   `json:"ai_mode"`
	ChatGPT          LockedSection   `json:"chatgpt"`
	Gemini           LockedSection   `json:"gemini"`
	CitedPages       LockedSection   `json:"cited_pages"`
	HistoricalTrend  LockedSection   `json:"historical_trend"`
	SubfolderURL     LockedSection   `json:"subfolder_url"`
	LocationName     string          `json:"location_name"`
	LanguageCode     string          `json:"language_code"`
	Device           string          `json:"device"`
	Honesty          string          `json:"honesty"`
}

type OverviewMetrics struct {
	Pages       Cell `json:"pages"`
	Traffic     Cell `json:"traffic"`
	TrafficCost Cell `json:"traffic_cost"`
	CitedPages  Cell `json:"cited_pages"`
}

type TrendReport struct {
	Status  string        `json:"status"`
	Hint    string        `json:"hint"`
	Buckets []TrendBucket `json:"buckets"`
}

type TrendBucket struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Color string  `json:"color"`
}

type PageRow struct {
	URL           string   `json:"url"`
	Traffic       float64  `json:"traffic"`
	TrafficPct    *float64 `json:"traffic_pct,omitempty"`
	Keywords      int      `json:"keywords"`
	Pos1          int      `json:"pos_1"`
	Pos2To3       int      `json:"pos_2_3"`
	Pos4To10      int      `json:"pos_4_10"`
	TrafficCost   float64  `json:"traffic_cost,omitempty"`
	TrafficDiff   Cell     `json:"traffic_diff"`
	MainKeyword   Cell     `json:"main_keyword"`
	Referring     Cell     `json:"referring_domains"`
	LLMPrompts    Cell     `json:"llm_prompts"`
	Intent        Cell     `json:"intent"`
	SourceOrganic bool     `json:"source_organic"`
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

func alwaysNotImplemented() LockedSection {
	return LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"}
}

// BuildReports maps Labs relevant_pages onto Top Pages widgets.
// domainETV is used only when a cached Domain Explorer snapshot already
// succeeded — we do not invent traffic % from the page sample.
func BuildReports(limits Limits, result services.TopPagesResult, available bool, domainETV float64, domainETVOK bool) Reports {
	out := Reports{
		Overview: OverviewMetrics{
			Pages:       emptyCell(),
			Traffic:     emptyCell(),
			TrafficCost: emptyCell(),
			CitedPages:  notImplemented("Cited pages needs LLM mention history we do not store."),
		},
		Trend: TrendReport{
			Status:  "empty",
			Hint:    "Current DataForSEO Labs snapshot. Monthly history is not stored.",
			Buckets: []TrendBucket{},
		},
		Pages:            []PageRow{},
		TrafficDiff:      alwaysNotImplemented(),
		MainKeyword:      alwaysNotImplemented(),
		ReferringDomains: alwaysNotImplemented(),
		LLMPrompts:       alwaysNotImplemented(),
		SearchIntent:     alwaysNotImplemented(),
		AIOverviews:      alwaysNotImplemented(),
		AIMode:           alwaysNotImplemented(),
		ChatGPT:          alwaysNotImplemented(),
		Gemini:           alwaysNotImplemented(),
		CitedPages:       alwaysNotImplemented(),
		HistoricalTrend:  locked(limits.Historical, "Pro+"),
		SubfolderURL:     LockedSection{Locked: true, Status: "locked", Label: "Not implemented", RequiredPlan: "Pro+"},
		LocationName:     result.LocationName,
		LanguageCode:     result.LanguageCode,
		Device:           "desktop",
		Honesty:          DefaultHonesty(limits),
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

	pageCount := result.TotalCount
	if pageCount <= 0 {
		pageCount = len(result.Pages)
	}
	var trafficSum, costSum float64
	cap := limits.ResultsPerReport
	if cap <= 0 {
		cap = 10
	}
	for i, p := range result.Pages {
		if i >= cap {
			break
		}
		trafficSum += p.ETV
		costSum += p.TrafficCost
		row := PageRow{
			URL:           p.URL,
			Traffic:       p.ETV,
			Keywords:      p.Keywords,
			Pos1:          p.Pos1,
			Pos2To3:       p.Pos2To3,
			Pos4To10:      p.Pos4To10,
			TrafficCost:   p.TrafficCost,
			TrafficDiff:   notImplemented("Month-over-month traffic is not stored."),
			MainKeyword:   notImplemented("Needs a ranked-keywords pull per URL."),
			Referring:     notImplemented("Needs a backlinks pull per URL."),
			LLMPrompts:    notImplemented("LLM prompt volume is not in this Labs lookup."),
			Intent:        notImplemented("Page intent is not in this Labs lookup."),
			SourceOrganic: true,
		}
		if domainETVOK && domainETV > 0 && p.ETV > 0 {
			pct := (p.ETV / domainETV) * 100
			row.TrafficPct = &pct
		}
		out.Pages = append(out.Pages, row)
	}

	if result.PagesOK {
		out.Overview.Pages = numCell(float64(pageCount), "Ranking URLs in Google US top 100 (Labs relevant_pages)")
		out.Overview.Traffic = numCell(trafficSum, "Sum of Labs ETV on this page sample · not GSC")
		if costSum > 0 {
			out.Overview.TrafficCost = numCell(costSum, "Sum of Labs estimated paid traffic cost on this sample")
		}
		out.Trend.Status = "ok"
		out.Trend.Buckets = []TrendBucket{
			{Key: "pages", Label: "Organic pages", Value: float64(len(out.Pages)), Color: "#ff642d"},
			{Key: "traffic", Label: "Organic traffic", Value: trafficSum, Color: "#3d7eff"},
		}
	}
	return out
}

// DefaultHonesty is the always-visible source line.
func DefaultHonesty(limits Limits) string {
	return "Estimated from DataForSEO Labs relevant_pages (Google United States desktop). Not Search Console and not Traffic & Market clickstream. " +
		"This lookup returns up to " + strconv.Itoa(limits.ResultsPerReport) + " URLs, not Semrush's 10,000-row index. " +
		"Traffic difference, main keyword, referring domains, LLM prompts, AI sources, and monthly history stay Not implemented. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) +
		" Top Pages searches per day."
}
