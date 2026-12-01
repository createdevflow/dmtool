package keywordstrategy

import (
	"strconv"
	"strings"

	"backend/internal/keywordmagic"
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

type Row struct {
	Keyword      string       `json:"keyword"`
	Intent       string       `json:"intent"`
	Volume       int          `json:"volume"`
	KD           int          `json:"kd"`
	CPC          float64      `json:"cpc"`
	Competition  float64      `json:"competition"`
	Results      int64        `json:"results"`
	SerpFeatures []string     `json:"serp_features"`
	Trend        []TrendPoint `json:"trend"`
	Topic        string       `json:"topic"`
	Page         string       `json:"page"`
	PageKind     string       `json:"page_kind"`
	Question     bool         `json:"question"`
	IsSeed       bool         `json:"is_seed"`
}

type Page struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Kind     string `json:"kind"`
	Topic    string `json:"topic"`
	Parent   string `json:"parent,omitempty"`
	Volume   int    `json:"volume"`
	AvgKD    *int   `json:"avg_kd,omitempty"`
	Intent   string `json:"intent"`
	Keywords []Row  `json:"keywords"`
}

type Topic struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Volume int    `json:"volume"`
	AvgKD  *int   `json:"avg_kd,omitempty"`
	Pages  []Page `json:"pages"`
}

type Reports struct {
	Topics          []Topic       `json:"topics"`
	Pages           []Page        `json:"pages"`
	Rows            []Row         `json:"rows"`
	SeedTrend       []TrendPoint  `json:"seed_trend"`
	TopicVolumes    []Topic       `json:"topic_volumes"`
	TotalVolume     int           `json:"total_volume"`
	AverageKD       *int          `json:"average_kd,omitempty"`
	GenerateContent LockedSection `json:"generate_content"`
	Share           LockedSection `json:"share"`
	SavedKeywords   LockedSection `json:"saved_keywords"`
	DomainDiversity LockedSection `json:"domain_diversity"`
	SerpCompetitors LockedSection `json:"serp_competitors"`
	LocationName    string        `json:"location_name"`
	LanguageCode    string        `json:"language_code"`
	Honesty         string        `json:"honesty"`
}

func emptyReports(limits Limits, location, lang string) Reports {
	if location == "" {
		location = "United States"
	}
	if lang == "" {
		lang = "en"
	}
	return Reports{
		Topics:          []Topic{},
		Pages:           []Page{},
		Rows:            []Row{},
		SeedTrend:       []TrendPoint{},
		TopicVolumes:    []Topic{},
		GenerateContent: LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		Share:           LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		SavedKeywords:   LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		DomainDiversity: LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		SerpCompetitors: LockedSection{Locked: true, Status: "not_implemented", Label: "Not implemented"},
		LocationName:    location,
		LanguageCode:    lang,
		Honesty:         DefaultHonesty(limits),
	}
}

// BuildReports maps Labs Magic rows onto Topics / pillar pages / subpages.
func BuildReports(limits Limits, result services.KeywordMagicResult, available bool) Reports {
	out := emptyReports(limits, result.LocationName, result.LanguageCode)
	if !available {
		return out
	}
	capN := limits.ResultsPerList
	if capN <= 0 {
		capN = 50
	}
	magic := keywordmagic.BuildReports(keywordmagic.Limits{
		PlanLabel:        limits.PlanLabel,
		ResultsPerReport: capN,
	}, result, true)
	topics, pages, rows := mapMagic(magic)
	out.Topics = topics
	out.Pages = pages
	out.Rows = rows
	out.TopicVolumes = topics
	out.TotalVolume = magic.TotalVolume
	out.AverageKD = magic.AverageKD
	out.SeedTrend = copyTrend(magic.SeedTrend)
	return out
}

func mapMagic(magic keywordmagic.Reports) ([]Topic, []Page, []Row) {
	byGroup := map[string][]keywordmagic.Row{}
	for _, row := range magic.Rows {
		key := row.Group
		if key == "" {
			key = "seed"
		}
		byGroup[key] = append(byGroup[key], row)
	}
	topics := make([]Topic, 0, len(magic.Groups))
	pages := []Page{}
	rows := []Row{}
	for _, g := range magic.Groups {
		groupRows := byGroup[g.Key]
		if len(groupRows) == 0 {
			continue
		}
		pillarRows := []keywordmagic.Row{}
		subBy := map[string][]keywordmagic.Row{}
		for _, r := range groupRows {
			if r.Subgroup == "" {
				pillarRows = append(pillarRows, r)
				continue
			}
			subBy[r.Subgroup] = append(subBy[r.Subgroup], r)
		}
		if len(pillarRows) == 0 {
			pillarRows = groupRows
			subBy = map[string][]keywordmagic.Row{}
		}
		pillarTitle := highestVolumeKeyword(pillarRows)
		if pillarTitle == "" {
			pillarTitle = g.Label
		}
		pillar := makePage(g.Key, pillarTitle, "pillar", g.Key, "", pillarRows)
		topicPages := []Page{pillar}
		pages = append(pages, pillar)
		rows = append(rows, annotate(pillar)...)
		for _, child := range g.Children {
			subRows := subBy[child.Label]
			if len(subRows) == 0 {
				continue
			}
			title := highestVolumeKeyword(subRows)
			if title == "" {
				title = child.Label
			}
			sub := makePage(child.Key, title, "subpage", g.Key, pillar.Key, subRows)
			topicPages = append(topicPages, sub)
			pages = append(pages, sub)
			rows = append(rows, annotate(sub)...)
		}
		topics = append(topics, Topic{
			Key:    g.Key,
			Label:  g.Label,
			Volume: g.Volume,
			AvgKD:  g.AvgKD,
			Pages:  topicPages,
		})
	}
	return topics, pages, rows
}

func makePage(key, title, kind, topic, parent string, src []keywordmagic.Row) Page {
	kws := make([]Row, 0, len(src))
	vol, kdSum, kdN := 0, 0, 0
	intent := ""
	intentCount := map[string]int{}
	for _, r := range src {
		row := copyRow(r, topic, title, kind)
		kws = append(kws, row)
		vol += r.Volume
		if r.KD > 0 {
			kdSum += r.KD
			kdN++
		}
		if r.Intent != "" {
			intentCount[r.Intent]++
		}
	}
	best, bestN := "", 0
	for k, n := range intentCount {
		if n > bestN {
			best, bestN = k, n
		}
	}
	intent = best
	var avg *int
	if kdN > 0 {
		v := kdSum / kdN
		avg = &v
	}
	return Page{
		Key:      key,
		Title:    title,
		Kind:     kind,
		Topic:    topic,
		Parent:   parent,
		Volume:   vol,
		AvgKD:    avg,
		Intent:   intent,
		Keywords: kws,
	}
}

func annotate(page Page) []Row {
	out := make([]Row, len(page.Keywords))
	copy(out, page.Keywords)
	return out
}

func copyRow(r keywordmagic.Row, topic, page, kind string) Row {
	feats := r.SerpFeatures
	if feats == nil {
		feats = []string{}
	}
	return Row{
		Keyword:      r.Keyword,
		Intent:       r.Intent,
		Volume:       r.Volume,
		KD:           r.KD,
		CPC:          r.CPC,
		Competition:  r.Competition,
		Results:      r.Results,
		SerpFeatures: feats,
		Trend:        copyTrend(r.Trend),
		Topic:        topic,
		Page:         page,
		PageKind:     kind,
		Question:     r.Question,
		IsSeed:       r.IsSeed,
	}
}

func copyTrend(in []keywordmagic.TrendPoint) []TrendPoint {
	out := make([]TrendPoint, 0, len(in))
	for _, p := range in {
		out = append(out, TrendPoint{Year: p.Year, Month: p.Month, Volume: p.Volume})
	}
	return out
}

func highestVolumeKeyword(rows []keywordmagic.Row) string {
	best := ""
	vol := -1
	for _, r := range rows {
		if r.Volume > vol {
			vol = r.Volume
			best = r.Keyword
		}
	}
	return best
}

func DefaultHonesty(limits Limits) string {
	capN := limits.ResultsPerList
	if capN <= 0 {
		capN = 0
	}
	return "Estimated from DataForSEO Labs Google United States keyword suggestions and related searches for the first seed. Extra seeds are stored as labels. " +
		"Topics are leftover words after removing the seed; the highest-volume keyword in a group is the pillar candidate. " +
		"This is not Semrush's top-10 URL-overlap clustering and not a 10,000-keyword index. " +
		"This list shows up to " + strconv.Itoa(capN) + " Labs rows. " +
		"Generate content, Share, domain diversity, and potential SERP competitors stay Not implemented. Saved Keywords is a separate page. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.ActionsPerMonth) +
		" structuring actions per month."
}

func ParseSeeds(raw string, max int) []string {
	if max <= 0 {
		max = 5
	}
	repl := strings.NewReplacer("\r\n", "\n", ";", "\n")
	parts := strings.Split(repl.Replace(raw), ",")
	if !strings.Contains(raw, ",") {
		parts = strings.Split(repl.Replace(raw), "\n")
	} else {
		flat := []string{}
		for _, p := range parts {
			flat = append(flat, strings.Split(p, "\n")...)
		}
		parts = flat
	}
	seen := map[string]bool{}
	out := []string{}
	for _, p := range parts {
		kw := strings.ToLower(strings.TrimSpace(p))
		if kw == "" || seen[kw] {
			continue
		}
		seen[kw] = true
		out = append(out, kw)
		if len(out) >= max {
			break
		}
	}
	return out
}

func JoinSeeds(seeds []string) string {
	return strings.Join(seeds, ",")
}
