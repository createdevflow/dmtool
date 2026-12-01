package keywordmagic

import (
	"sort"
	"strconv"
	"strings"

	"backend/internal/services"
)

var questionWords = map[string]bool{
	"who": true, "what": true, "where": true, "when": true, "why": true, "how": true,
	"is": true, "are": true, "can": true, "do": true, "does": true, "did": true,
	"will": true, "should": true, "which": true, "whom": true, "whose": true,
}

type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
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
	Group        string       `json:"group"`
	Subgroup     string       `json:"subgroup"`
	Broad        bool         `json:"broad"`
	Phrase       bool         `json:"phrase"`
	Exact        bool         `json:"exact"`
	Related      bool         `json:"related"`
	Question     bool         `json:"question"`
	IsSeed       bool         `json:"is_seed"`
}

type Group struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Count    int     `json:"count"`
	Volume   int     `json:"volume"`
	AvgKD    *int    `json:"avg_kd,omitempty"`
	Parent   string  `json:"parent,omitempty"`
	Children []Group `json:"children,omitempty"`
}

type LockedSection struct {
	Locked bool   `json:"locked"`
	Status string `json:"status"`
	Label  string `json:"label"`
}

type Reports struct {
	Rows             []Row         `json:"rows"`
	Groups           []Group       `json:"groups"`
	SeedTrend        []TrendPoint  `json:"seed_trend"`
	TotalVolume      int           `json:"total_volume"`
	AverageKD        *int          `json:"average_kd,omitempty"`
	PKD              Cell          `json:"pkd"`
	PotentialTraffic Cell          `json:"potential_traffic"`
	RelatedPercent   Cell          `json:"related_percent"`
	Personalized     LockedSection `json:"personalized"`
	MagicV2          LockedSection `json:"magic_v2"`
	LocationName     string        `json:"location_name"`
	LanguageCode     string        `json:"language_code"`
	Honesty          string        `json:"honesty"`
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func emptyReports(limits Limits, location, lang string) Reports {
	if location == "" {
		location = "United States"
	}
	if lang == "" {
		lang = "en"
	}
	return Reports{
		Rows:             []Row{},
		Groups:           []Group{},
		SeedTrend:        []TrendPoint{},
		PKD:              notImplemented("Personal Keyword Difficulty is a Semrush AI score and is not computed."),
		PotentialTraffic: notImplemented("Potential Traffic is a Semrush AI estimate and is not computed."),
		RelatedPercent:   notImplemented("Related % needs top-20 URL overlap between the seed and each keyword."),
		Personalized:     LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		MagicV2:          LockedSection{Locked: false, Status: "not_implemented", Label: "Not implemented"},
		LocationName:     location,
		LanguageCode:     lang,
		Honesty:          DefaultHonesty(limits),
	}
}

// BuildReports maps Labs suggestions + related keywords onto the Magic table.
func BuildReports(limits Limits, result services.KeywordMagicResult, available bool) Reports {
	out := emptyReports(limits, result.LocationName, result.LanguageCode)
	if !available {
		return out
	}
	seed := strings.ToLower(strings.TrimSpace(result.Seed))
	merged := mergeRows(seed, result.Suggestions, result.Related, limits.ResultsPerReport)
	out.Rows = merged
	out.Groups = buildGroups(merged)
	out.TotalVolume = sumVolume(merged)
	out.AverageKD = avgKD(merged)
	for _, row := range merged {
		if row.IsSeed {
			out.SeedTrend = row.Trend
			break
		}
	}
	return out
}

func mergeRows(seed string, suggestions, related []services.MagicKeyword, capN int) []Row {
	byKW := map[string]*Row{}
	order := []string{}
	add := func(item services.MagicKeyword) {
		kw := strings.ToLower(strings.TrimSpace(item.Keyword))
		if kw == "" {
			return
		}
		row, ok := byKW[kw]
		if !ok {
			r := labsRow(seed, item)
			byKW[kw] = &r
			order = append(order, kw)
			return
		}
		if item.Source == "related" {
			row.Related = true
		}
		if item.Source == "suggestion" {
			keepRelated := row.Related
			if item.SearchVolume >= row.Volume || !row.Broad {
				next := labsRow(seed, item)
				next.Related = keepRelated
				*row = next
			} else {
				row.Broad = true
				row.Phrase = containsAllWords(kw, seed)
				row.Exact = containsContiguousPhrase(kw, seed)
			}
		}
	}
	for _, item := range suggestions {
		add(item)
	}
	for _, item := range related {
		add(item)
	}
	if capN <= 0 {
		capN = 10
	}
	out := make([]Row, 0, len(order))
	for _, kw := range order {
		out = append(out, *byKW[kw])
		if len(out) >= capN {
			break
		}
	}
	return out
}

func labsRow(seed string, item services.MagicKeyword) Row {
	kw := strings.ToLower(strings.TrimSpace(item.Keyword))
	group, sub := leftoverGroup(seed, kw)
	feats := item.SerpFeatures
	if feats == nil {
		feats = []string{}
	}
	row := Row{
		Keyword:      kw,
		Intent:       item.LabsIntent,
		Volume:       item.SearchVolume,
		KD:           item.KD,
		CPC:          item.CPC,
		Competition:  item.Competition,
		Results:      item.SeResultsCount,
		SerpFeatures: feats,
		Trend:        trendPoints(item.MonthlySearches),
		Group:        group,
		Subgroup:     sub,
		Question:     isQuestion(kw),
		IsSeed:       kw == seed,
	}
	if item.Source == "suggestion" {
		row.Broad = true
		row.Phrase = containsAllWords(kw, seed)
		row.Exact = containsContiguousPhrase(kw, seed)
	}
	if item.Source == "related" {
		row.Related = true
	}
	return row
}

func leftoverGroup(seed, kw string) (group, subgroup string) {
	left := leftoverTokens(seed, kw)
	if len(left) == 0 {
		return "seed", ""
	}
	group = left[0]
	if len(left) > 1 {
		subgroup = left[1]
	}
	return group, subgroup
}

func leftoverTokens(seed, kw string) []string {
	seedSet := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(seed)) {
		seedSet[w] = true
	}
	out := []string{}
	for _, w := range strings.Fields(strings.ToLower(kw)) {
		if seedSet[w] {
			continue
		}
		out = append(out, w)
	}
	return out
}

func buildGroups(rows []Row) []Group {
	type acc struct {
		count, volume, kdSum, kdN int
		children                  map[string]*acc
	}
	root := map[string]*acc{}
	for _, row := range rows {
		key := row.Group
		if key == "" {
			key = "seed"
		}
		g := root[key]
		if g == nil {
			g = &acc{children: map[string]*acc{}}
			root[key] = g
		}
		g.count++
		g.volume += row.Volume
		if row.KD > 0 {
			g.kdSum += row.KD
			g.kdN++
		}
		if row.Subgroup == "" {
			continue
		}
		c := g.children[row.Subgroup]
		if c == nil {
			c = &acc{children: map[string]*acc{}}
			g.children[row.Subgroup] = c
		}
		c.count++
		c.volume += row.Volume
		if row.KD > 0 {
			c.kdSum += row.KD
			c.kdN++
		}
	}
	keys := make([]string, 0, len(root))
	for k := range root {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if root[keys[i]].volume != root[keys[j]].volume {
			return root[keys[i]].volume > root[keys[j]].volume
		}
		return keys[i] < keys[j]
	})
	out := make([]Group, 0, len(keys))
	for _, k := range keys {
		g := root[k]
		item := Group{Key: k, Label: k, Count: g.count, Volume: g.volume, AvgKD: ptrKD(g.kdSum, g.kdN), Children: []Group{}}
		ckeys := make([]string, 0, len(g.children))
		for ck := range g.children {
			ckeys = append(ckeys, ck)
		}
		sort.Slice(ckeys, func(i, j int) bool {
			if g.children[ckeys[i]].volume != g.children[ckeys[j]].volume {
				return g.children[ckeys[i]].volume > g.children[ckeys[j]].volume
			}
			return ckeys[i] < ckeys[j]
		})
		for _, ck := range ckeys {
			c := g.children[ck]
			item.Children = append(item.Children, Group{
				Key:    k + "/" + ck,
				Label:  ck,
				Count:  c.count,
				Volume: c.volume,
				AvgKD:  ptrKD(c.kdSum, c.kdN),
				Parent: k,
			})
		}
		out = append(out, item)
	}
	return out
}

func ptrKD(sum, n int) *int {
	if n == 0 {
		return nil
	}
	v := sum / n
	return &v
}

func sumVolume(rows []Row) int {
	n := 0
	for _, r := range rows {
		n += r.Volume
	}
	return n
}

func avgKD(rows []Row) *int {
	sum, n := 0, 0
	for _, r := range rows {
		if r.KD > 0 {
			sum += r.KD
			n++
		}
	}
	return ptrKD(sum, n)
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

func containsContiguousPhrase(kw, seed string) bool {
	k := " " + strings.Join(strings.Fields(strings.ToLower(kw)), " ") + " "
	p := " " + strings.Join(strings.Fields(strings.ToLower(seed)), " ") + " "
	if strings.TrimSpace(p) == "" {
		return false
	}
	return strings.Contains(k, p)
}

func containsAllWords(kw, seed string) bool {
	have := map[string]int{}
	for _, w := range strings.Fields(strings.ToLower(kw)) {
		have[w]++
	}
	for _, w := range strings.Fields(strings.ToLower(seed)) {
		if have[w] == 0 {
			return false
		}
		have[w]--
	}
	return len(strings.Fields(seed)) > 0
}

func isQuestion(kw string) bool {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(kw)))
	if len(parts) == 0 {
		return false
	}
	return questionWords[parts[0]]
}

func DefaultHonesty(limits Limits) string {
	return "Estimated from DataForSEO Labs Google United States keyword suggestions and related searches. Not Search Console. " +
		"This report shows up to " + strconv.Itoa(limits.ResultsPerReport) + " Labs rows (Semrush's index is larger). " +
		"Groups are leftover words after removing the seed, not Semrush's topic index. " +
		"PKD, Potential Traffic, Related %, and Keyword Magic Tool 2.0 stay Not implemented. Saved Keywords and Keyword Strategy Builder are separate pages. " +
		"Empty cells stay —. " + limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) +
		" Keyword Magic reports per day."
}
