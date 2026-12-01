package savedkeywords

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"backend/internal/keywordoverview"
	"backend/internal/models"
	"backend/internal/services"
)

type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

type LockedSection struct {
	Locked bool   `json:"locked"`
	Status string `json:"status"`
	Label  string `json:"label"`
}

type TrendPoint struct {
	Year   int `json:"year"`
	Month  int `json:"month"`
	Volume int `json:"volume"`
}

type ChartBar struct {
	Keyword string `json:"keyword"`
	Volume  int    `json:"volume"`
}

type Row struct {
	Keyword      string       `json:"keyword"`
	Tags         []string     `json:"tags"`
	Intent       string       `json:"intent"`
	Volume       int          `json:"volume"`
	KD           int          `json:"kd"`
	CPC          float64      `json:"cpc"`
	Competition  float64      `json:"competition"`
	Results      int64        `json:"results"`
	SerpFeatures []string     `json:"serp_features"`
	Trend        []TrendPoint `json:"trend"`
	Found        bool         `json:"found"`
	Updated      string       `json:"updated,omitempty"`
}

type Reports struct {
	Rows            []Row         `json:"rows"`
	VolumeChart     []ChartBar    `json:"volume_chart"`
	KeywordCount    int           `json:"keyword_count"`
	TotalVolume     int           `json:"total_volume"`
	AverageKD       *int          `json:"average_kd,omitempty"`
	GenerateContent LockedSection `json:"generate_content"`
	Share           LockedSection `json:"share"`
	TopCompetitors  LockedSection `json:"top_competitors"`
	SendToTracking  LockedSection `json:"send_to_tracking"`
	TopicsFilter    LockedSection `json:"topics_filter"`
	SharedWithMe    LockedSection `json:"shared_with_me"`
	LocationName    string        `json:"location_name"`
	LanguageCode    string        `json:"language_code"`
	Honesty         string        `json:"honesty"`
}

func emptyReports(limits Limits) Reports {
	return Reports{
		Rows:            []Row{},
		VolumeChart:     []ChartBar{},
		GenerateContent: LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		Share:           LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		TopCompetitors:  LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		SendToTracking:  LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		TopicsFilter:    LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		SharedWithMe:    LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		LocationName:    "United States",
		LanguageCode:    "en",
		Honesty:         DefaultHonesty(limits),
	}
}

// BuildReports maps stored list items onto the Saved Keywords table.
func BuildReports(limits Limits, items []models.SavedKeywordItem) Reports {
	out := emptyReports(limits)
	if len(items) == 0 {
		return out
	}
	kdSum, kdN := 0, 0
	for _, item := range items {
		row := rowFromItem(item)
		out.Rows = append(out.Rows, row)
		if row.Found {
			out.TotalVolume += row.Volume
			if row.KD > 0 {
				kdSum += row.KD
				kdN++
			}
		}
		if row.Found && row.Volume > 0 {
			out.VolumeChart = append(out.VolumeChart, ChartBar{Keyword: row.Keyword, Volume: row.Volume})
		}
	}
	out.KeywordCount = len(out.Rows)
	if kdN > 0 {
		avg := kdSum / kdN
		out.AverageKD = &avg
	}
	sort.Slice(out.VolumeChart, func(i, j int) bool {
		if out.VolumeChart[i].Volume != out.VolumeChart[j].Volume {
			return out.VolumeChart[i].Volume > out.VolumeChart[j].Volume
		}
		return out.VolumeChart[i].Keyword < out.VolumeChart[j].Keyword
	})
	if len(out.VolumeChart) > 20 {
		out.VolumeChart = out.VolumeChart[:20]
	}
	return out
}

func rowFromItem(item models.SavedKeywordItem) Row {
	tags := ParseTags(item.Tags)
	if tags == nil {
		tags = []string{}
	}
	row := Row{
		Keyword:      item.Keyword,
		Tags:         tags,
		Intent:       item.Intent,
		Volume:       item.Volume,
		KD:           item.KD,
		CPC:          item.CPC,
		Competition:  item.Competition,
		Results:      item.Results,
		SerpFeatures: []string{},
		Trend:        []TrendPoint{},
		Found:        item.Found,
	}
	if !item.FetchedAt.IsZero() {
		row.Updated = item.FetchedAt.UTC().Format("2006-01-02")
	}
	if item.SerpFeatures != "" {
		var feats []string
		if json.Unmarshal([]byte(item.SerpFeatures), &feats) == nil && feats != nil {
			row.SerpFeatures = feats
		}
	}
	if item.Trend != "" {
		var pts []TrendPoint
		if json.Unmarshal([]byte(item.Trend), &pts) == nil && pts != nil {
			row.Trend = pts
		}
	}
	return row
}

// ItemFromSnapshot stores Labs metrics on a list row.
func ItemFromSnapshot(listID, userID uint, snap keywordoverview.Snapshot, tags []string) models.SavedKeywordItem {
	item := models.SavedKeywordItem{
		ListID:    listID,
		UserID:    userID,
		Keyword:   snap.Keyword,
		Tags:      JoinTags(tags),
		Found:     snap.Found,
		FetchedAt: snap.FetchedAt,
	}
	if snap.Found {
		m := snap.Metrics
		item.Intent = m.LabsIntent
		item.Volume = m.SearchVolume
		item.KD = m.KD
		item.CPC = m.CPC
		item.Competition = m.Competition
		item.Results = m.SeResultsCount
		feats := m.SerpFeatures
		if feats == nil {
			feats = []string{}
		}
		raw, _ := json.Marshal(feats)
		item.SerpFeatures = string(raw)
		pts := trendPoints(m.MonthlySearches)
		tr, _ := json.Marshal(pts)
		item.Trend = string(tr)
	}
	return item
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

type IncomingKeyword struct {
	Keyword string
	Tags    []string
}

// ParseKeywordLines reads one keyword per line. Extra comma fields are tags.
func ParseKeywordLines(raw string, max int) []IncomingKeyword {
	if max <= 0 {
		max = 10
	}
	repl := strings.NewReplacer("\r\n", "\n", ";", "\n")
	parts := strings.Split(repl.Replace(raw), "\n")
	seen := map[string]bool{}
	out := []IncomingKeyword{}
	for _, p := range parts {
		line := strings.TrimSpace(p)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		kw := strings.ToLower(strings.TrimSpace(fields[0]))
		if kw == "" || seen[kw] {
			continue
		}
		seen[kw] = true
		tags := []string{}
		for _, t := range fields[1:] {
			tag := strings.ToLower(strings.TrimSpace(t))
			if tag != "" {
				tags = append(tags, tag)
			}
		}
		out = append(out, IncomingKeyword{Keyword: kw, Tags: tags})
		if len(out) >= max {
			break
		}
	}
	return out
}

func ParseTags(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := []string{}
	seen := map[string]bool{}
	for _, p := range parts {
		t := strings.ToLower(strings.TrimSpace(p))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func JoinTags(tags []string) string {
	return strings.Join(ParseTags(strings.Join(tags, ",")), ",")
}

func MergeTags(existing string, extra []string) string {
	return JoinTags(append(ParseTags(existing), extra...))
}

func DefaultHonesty(limits Limits) string {
	return "Estimated from DataForSEO Labs Google United States keyword_overview for keywords you add. " +
		"Each Add fetches up to " + strconv.Itoa(limits.KeywordsPerAdd) + " Labs rows. A list can store up to " +
		strconv.Itoa(limits.ListCapacity) + " keywords. This is not a live 5,000-row Semrush index. " +
		"Top Competitors, Generate content, Share, Topics, and Send to Position Tracking stay Not implemented. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.AddsPerDay) +
		" adds per day, " + strconv.Itoa(limits.RefreshesPerMonth) + " metric refreshes per month."
}
