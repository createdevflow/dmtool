package keywordoverview

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"backend/internal/services"
)

var questionWords = map[string]bool{
	"who": true, "what": true, "where": true, "when": true, "why": true, "how": true,
	"is": true, "are": true, "can": true, "do": true, "does": true, "did": true,
	"will": true, "should": true, "which": true, "whom": true, "whose": true,
}

// Cell is one metric. Empty stays "empty"; we never invent a score.
type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

// Snapshot is the cached Labs hit for one keyword.
type Snapshot struct {
	Keyword      string                      `json:"keyword"`
	Found        bool                        `json:"found"`
	Metrics      services.KeywordLabsMetrics `json:"metrics"`
	Source       string                      `json:"source"`
	LocationCode int                         `json:"location_code"`
	LocationName string                      `json:"location_name"`
	LanguageCode string                      `json:"language_code"`
	FetchedAt    time.Time                   `json:"fetched_at"`
}

// Reports is the Semrush Keyword Overview payload.
type Reports struct {
	Overview       OverviewMetrics `json:"overview"`
	Trend          []TrendPoint    `json:"trend"`
	SerpFeatures   []string        `json:"serp_features"`
	Variations     []IdeaRow       `json:"variations"`
	Questions      []IdeaRow       `json:"questions"`
	Clusters       LockedSection   `json:"clusters"`
	SERPAnalysis   LockedSection   `json:"serp_analysis"`
	Ads            LockedSection   `json:"ads"`
	PLA            LockedSection   `json:"pla"`
	AdHistory      LockedSection   `json:"ad_history"`
	GlobalVolume   Cell            `json:"global_volume"`
	Personalized   LockedSection   `json:"personalized"`
	HistoricalDate LockedSection   `json:"historical_date"`
	LocationName   string          `json:"location_name"`
	LanguageCode   string          `json:"language_code"`
	Honesty        string          `json:"honesty"`
}

type OverviewMetrics struct {
	Volume             Cell `json:"volume"`
	GlobalVolume       Cell `json:"global_volume"`
	KD                 Cell `json:"kd"`
	Intent             Cell `json:"intent"`
	CPC                Cell `json:"cpc"`
	CompetitiveDensity Cell `json:"competitive_density"`
	Results            Cell `json:"results"`
	PKD                Cell `json:"pkd"`
	PotentialTraffic   Cell `json:"potential_traffic"`
	TopicalAuthority   Cell `json:"topical_authority"`
	PotentialPosition  Cell `json:"potential_position"`
}

type TrendPoint struct {
	Year   int `json:"year"`
	Month  int `json:"month"`
	Volume int `json:"volume"`
}

type IdeaRow struct {
	Keyword      string  `json:"keyword"`
	SearchVolume int     `json:"search_volume"`
	CPC          float64 `json:"cpc"`
	KD           int     `json:"kd"`
}

type BulkRow struct {
	Keyword            string       `json:"keyword"`
	Found              bool         `json:"found"`
	Volume             Cell         `json:"volume"`
	Intent             Cell         `json:"intent"`
	KD                 Cell         `json:"kd"`
	CPC                Cell         `json:"cpc"`
	CompetitiveDensity Cell         `json:"competitive_density"`
	Results            Cell         `json:"results"`
	SerpFeatures       []string     `json:"serp_features"`
	Trend              []TrendPoint `json:"trend"`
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

func textCell(s, hint string) Cell {
	if s == "" {
		return emptyCell()
	}
	return Cell{Text: s, Status: "ok", Hint: hint}
}

func locked(on bool, required string) LockedSection {
	if on {
		return LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"}
	}
	return LockedSection{Locked: true, Status: "locked", Label: "Upgrade to unlock", RequiredPlan: required}
}

func emptyReports(limits Limits, location, lang string) Reports {
	if location == "" {
		location = "United States"
	}
	if lang == "" {
		lang = "en"
	}
	return Reports{
		Overview: OverviewMetrics{
			Volume:             emptyCell(),
			GlobalVolume:       notImplemented("Global volume needs every country database. This lookup is Google United States only."),
			KD:                 emptyCell(),
			Intent:             emptyCell(),
			CPC:                emptyCell(),
			CompetitiveDensity: emptyCell(),
			Results:            emptyCell(),
			PKD:                notImplemented("Personal Keyword Difficulty is a Semrush AI score and is not computed."),
			PotentialTraffic:   notImplemented("Potential Traffic is a Semrush AI estimate and is not computed."),
			TopicalAuthority:   notImplemented("Topical Authority is a Semrush AI score and is not computed."),
			PotentialPosition:  notImplemented("Potential SERP Position is not computed."),
		},
		Trend:          []TrendPoint{},
		SerpFeatures:   []string{},
		Variations:     []IdeaRow{},
		Questions:      []IdeaRow{},
		Clusters:       LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		SERPAnalysis:   LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		Ads:            LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		PLA:            LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		AdHistory:      LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		GlobalVolume:   notImplemented("This lookup is Google United States only."),
		Personalized:   LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		HistoricalDate: locked(limits.Historical, "Pro+"),
		LocationName:   location,
		LanguageCode:   lang,
		Honesty:        DefaultHonesty(limits),
	}
}

// BuildReports maps one Labs keyword hit plus related keywords onto Overview widgets.
func BuildReports(limits Limits, snap Snapshot, related []services.RelatedKeyword, available bool) Reports {
	out := emptyReports(limits, snap.LocationName, snap.LanguageCode)
	if !available || !snap.Found {
		return out
	}
	m := snap.Metrics
	out.Overview.Volume = numCell(float64(m.SearchVolume), "Labs average monthly searches · Google US · not GSC")
	out.Overview.KD = numCell(float64(m.KD), "Labs keyword difficulty 0–100")
	out.Overview.Intent = textCell(m.LabsIntent, "Labs main search intent")
	out.Overview.CPC = numCell(m.CPC, "Labs average CPC (USD)")
	out.Overview.CompetitiveDensity = numCell(m.Competition, "Labs paid competition 0–1")
	if m.SeResultsCount > 0 {
		out.Overview.Results = numCell(float64(m.SeResultsCount), "Labs SERP results count")
	}
	out.Trend = trendPoints(m.MonthlySearches)
	if m.SerpFeatures == nil {
		m.SerpFeatures = []string{}
	}
	out.SerpFeatures = m.SerpFeatures
	out.Questions, out.Variations = splitIdeas(related)
	return out
}

// BuildBulkRows maps cached/live Labs hits for Bulk Analysis.
func BuildBulkRows(snaps []Snapshot) []BulkRow {
	out := make([]BulkRow, 0, len(snaps))
	for _, snap := range snaps {
		row := BulkRow{
			Keyword:            snap.Keyword,
			Found:              snap.Found,
			Volume:             emptyCell(),
			Intent:             emptyCell(),
			KD:                 emptyCell(),
			CPC:                emptyCell(),
			CompetitiveDensity: emptyCell(),
			Results:            emptyCell(),
			SerpFeatures:       []string{},
			Trend:              []TrendPoint{},
		}
		if snap.Found {
			m := snap.Metrics
			row.Volume = numCell(float64(m.SearchVolume), "")
			row.Intent = textCell(m.LabsIntent, "")
			row.KD = numCell(float64(m.KD), "")
			row.CPC = numCell(m.CPC, "")
			row.CompetitiveDensity = numCell(m.Competition, "")
			if m.SeResultsCount > 0 {
				row.Results = numCell(float64(m.SeResultsCount), "")
			}
			if m.SerpFeatures == nil {
				m.SerpFeatures = []string{}
			}
			row.SerpFeatures = m.SerpFeatures
			row.Trend = trendPoints(m.MonthlySearches)
		}
		out = append(out, row)
	}
	return out
}

func trendPoints(raw []services.MonthlySearch) []TrendPoint {
	cp := append([]services.MonthlySearch{}, raw...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].Year != cp[j].Year {
			return cp[i].Year < cp[j].Year
		}
		return cp[i].Month < cp[j].Month
	})
	out := make([]TrendPoint, 0, len(cp))
	for _, p := range cp {
		out = append(out, TrendPoint{Year: p.Year, Month: p.Month, Volume: p.SearchVolume})
	}
	return out
}

func splitIdeas(related []services.RelatedKeyword) (questions, variations []IdeaRow) {
	questions = []IdeaRow{}
	variations = []IdeaRow{}
	for _, r := range related {
		row := IdeaRow{Keyword: r.Keyword, SearchVolume: r.SearchVolume, CPC: r.CPC, KD: r.KD}
		if isQuestion(r.Keyword) {
			if len(questions) < 8 {
				questions = append(questions, row)
			}
			continue
		}
		if len(variations) < 8 {
			variations = append(variations, row)
		}
	}
	return questions, variations
}

func isQuestion(kw string) bool {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(kw)))
	if len(parts) == 0 {
		return false
	}
	return questionWords[parts[0]]
}

// DefaultHonesty is the always-visible source line.
func DefaultHonesty(limits Limits) string {
	return "Estimated from DataForSEO Labs Google United States. Not Search Console. " +
		"Global volume, PKD, Potential Traffic, Topical Authority, SERP Analysis, ads, and Keyword Strategy clusters stay Not implemented. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) +
		" Keyword Overview searches per day."
}
