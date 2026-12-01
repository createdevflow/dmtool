package contentideas

import (
	"sort"
	"strings"

	"backend/internal/services"
)

var questionWords = map[string]bool{
	"who": true, "what": true, "where": true, "when": true, "why": true, "how": true,
	"is": true, "are": true, "can": true, "do": true, "does": true, "did": true,
	"will": true, "should": true, "which": true, "whom": true, "whose": true,
}

// Cell is an honest metric cell. Empty stays —. Invented scores use not_implemented.
type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

// Headline is a Google organic title for the seed, not a most-shared BuzzSumo headline.
type Headline struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Domain   string `json:"domain"`
	Position int    `json:"position"`
}

// Subtopic is a leftover-word group from Labs keywords.
type Subtopic struct {
	Key        string     `json:"key"`
	Label      string     `json:"label"`
	Volume     int        `json:"volume"`
	AvgKD      *int       `json:"avg_kd,omitempty"`
	KeywordN   int        `json:"keyword_n"`
	Covered    bool       `json:"covered"`
	Headlines  []Headline `json:"headlines"`
	Questions  []string   `json:"questions"`
	Related    []string   `json:"related"`
	Keywords   []string   `json:"keywords"`
	Efficiency Cell       `json:"efficiency"`
	Facebook   Cell       `json:"facebook"`
	Backlinks  Cell       `json:"backlinks"`
}

// TopicReports is the Topic Research payload.
type TopicReports struct {
	Subtopics       []Subtopic `json:"subtopics"`
	Headlines       []Headline `json:"headlines"`
	Questions       []string   `json:"questions"`
	RelatedSearches []string   `json:"related_searches"`
	TotalVolume     int        `json:"total_volume"`
	TopicEfficiency Cell       `json:"topic_efficiency"`
	Facebook        Cell       `json:"facebook"`
	Trello          Cell       `json:"trello"`
	LocationName    string     `json:"location_name"`
	LanguageCode    string     `json:"language_code"`
	Honesty         string     `json:"honesty"`
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func TopicHonesty(limits TopicLimits) string {
	_ = limits
	return "Subtopics are leftover-word groups from DataForSEO Labs suggestions and related keywords (Google United States). Headlines are organic titles from a depth-10 Google SERP for the seed, not most-shared headlines. A green card means the leftover token appears in up to 15 Labs ranked keywords for the competitor domain, not a top-100 SERP. Topic efficiency, Facebook engagements, and Trello stay Not implemented. Empty cells stay —."
}

func emptyTopicReports(limits TopicLimits, location, lang string) TopicReports {
	if location == "" {
		location = "United States"
	}
	if lang == "" {
		lang = "en"
	}
	return TopicReports{
		Subtopics:       []Subtopic{},
		Headlines:       []Headline{},
		Questions:       []string{},
		RelatedSearches: []string{},
		TopicEfficiency: notImplemented("Semrush topic efficiency is a KD + volume score we do not compute."),
		Facebook:        notImplemented("Facebook engagements need a social index we do not have."),
		Trello:          notImplemented("Send to Trello stays Not implemented."),
		LocationName:    location,
		LanguageCode:    lang,
		Honesty:         TopicHonesty(limits),
	}
}

// TopicVendor is the cached vendor payload for Topic Research.
type TopicVendor struct {
	Seed        string                      `json:"seed"`
	Competitor  string                      `json:"competitor"`
	Magic       services.KeywordMagicResult `json:"magic"`
	Headlines   []Headline                  `json:"headlines"`
	HeadlinesOK bool                        `json:"headlines_ok"`
	CoveredKWs  []string                    `json:"covered_keywords"`
	CoveredOK   bool                        `json:"covered_ok"`
	FetchedAt   string                      `json:"fetched_at"`
}

func (v TopicVendor) HasAnyData() bool {
	return v.Magic.HasAnyData() || len(v.Headlines) > 0
}

// BuildTopicReports groups Labs rows into subtopic cards.
func BuildTopicReports(limits TopicLimits, v TopicVendor, available bool) TopicReports {
	out := emptyTopicReports(limits, v.Magic.LocationName, v.Magic.LanguageCode)
	if !available {
		return out
	}
	seed := strings.ToLower(strings.TrimSpace(v.Seed))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(v.Magic.Seed))
	}
	rows := mergeMagic(seed, v.Magic.Suggestions, v.Magic.Related, limits.ResultsPerReport)
	covered := map[string]bool{}
	for _, kw := range v.CoveredKWs {
		covered[strings.ToLower(strings.TrimSpace(kw))] = true
	}
	groups := map[string]*Subtopic{}
	order := []string{}
	questions := []string{}
	related := []string{}
	seenQ := map[string]bool{}
	seenR := map[string]bool{}
	total := 0
	kdSum, kdN := 0, 0
	for _, row := range rows {
		total += row.volume
		if row.kd > 0 {
			kdSum += row.kd
			kdN++
		}
		key := row.group
		if key == "" {
			key = "seed"
		}
		g := groups[key]
		if g == nil {
			g = &Subtopic{
				Key:        key,
				Label:      key,
				Headlines:  []Headline{},
				Questions:  []string{},
				Related:    []string{},
				Keywords:   []string{},
				Efficiency: notImplemented("Semrush topic efficiency is not computed. Sort uses volume, then KD."),
				Facebook:   notImplemented("Facebook engagements are not in this lookup."),
				Backlinks:  notImplemented("Headline backlinks are not in this lookup."),
			}
			groups[key] = g
			order = append(order, key)
		}
		g.KeywordN++
		g.Volume += row.volume
		if row.kd > 0 {
			if g.AvgKD == nil {
				z := 0
				g.AvgKD = &z
			}
			// running mean stored as int: recompute later
		}
		g.Keywords = append(g.Keywords, row.keyword)
		if row.question && !seenQ[row.keyword] {
			seenQ[row.keyword] = true
			questions = append(questions, row.keyword)
			g.Questions = append(g.Questions, row.keyword)
		}
		if row.related && !seenR[row.keyword] {
			seenR[row.keyword] = true
			related = append(related, row.keyword)
			g.Related = append(g.Related, row.keyword)
		}
		if covered[row.keyword] {
			g.Covered = true
		} else {
			for ck := range covered {
				if strings.Contains(ck, key) || strings.Contains(row.keyword, ck) {
					g.Covered = true
					break
				}
			}
		}
	}
	// attach avg KD
	type acc struct{ sum, n int }
	kdAcc := map[string]acc{}
	for _, row := range rows {
		key := row.group
		if key == "" {
			key = "seed"
		}
		a := kdAcc[key]
		if row.kd > 0 {
			a.sum += row.kd
			a.n++
			kdAcc[key] = a
		}
	}
	out.Headlines = v.Headlines
	if out.Headlines == nil {
		out.Headlines = []Headline{}
	}
	for i := range out.Headlines {
		if len(order) == 0 {
			break
		}
		g := groups[order[0]]
		if g != nil && len(g.Headlines) < 10 {
			g.Headlines = append(g.Headlines, out.Headlines[i])
		}
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := groups[order[i]], groups[order[j]]
		if a.Volume != b.Volume {
			return a.Volume > b.Volume
		}
		ak, bk := 999, 999
		if a.AvgKD != nil {
			ak = *a.AvgKD
		}
		if b.AvgKD != nil {
			bk = *b.AvgKD
		}
		if ka, ok := kdAcc[order[i]]; ok && ka.n > 0 {
			ak = ka.sum / ka.n
		}
		if kb, ok := kdAcc[order[j]]; ok && kb.n > 0 {
			bk = kb.sum / kb.n
		}
		if ak != bk {
			return ak < bk
		}
		return order[i] < order[j]
	})
	out.Subtopics = make([]Subtopic, 0, len(order))
	for _, key := range order {
		g := groups[key]
		if a, ok := kdAcc[key]; ok && a.n > 0 {
			v := a.sum / a.n
			g.AvgKD = &v
		}
		out.Subtopics = append(out.Subtopics, *g)
	}
	out.Questions = questions
	out.RelatedSearches = related
	out.TotalVolume = total
	return out
}

type magicRow struct {
	keyword  string
	volume   int
	kd       int
	group    string
	question bool
	related  bool
}

func mergeMagic(seed string, suggestions, related []services.MagicKeyword, capN int) []magicRow {
	byKW := map[string]*magicRow{}
	order := []string{}
	add := func(item services.MagicKeyword) {
		kw := strings.ToLower(strings.TrimSpace(item.Keyword))
		if kw == "" {
			return
		}
		row, ok := byKW[kw]
		if !ok {
			group, _ := leftoverGroup(seed, kw)
			r := magicRow{
				keyword:  kw,
				volume:   item.SearchVolume,
				kd:       item.KD,
				group:    group,
				question: isQuestion(kw),
				related:  item.Source == "related",
			}
			byKW[kw] = &r
			order = append(order, kw)
			return
		}
		if item.Source == "related" {
			row.related = true
		}
		if item.SearchVolume > row.volume {
			row.volume = item.SearchVolume
			row.kd = item.KD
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
	out := make([]magicRow, 0, len(order))
	for _, kw := range order {
		out = append(out, *byKW[kw])
		if len(out) >= capN {
			break
		}
	}
	return out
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

func isQuestion(kw string) bool {
	fields := strings.Fields(strings.ToLower(kw))
	if len(fields) == 0 {
		return false
	}
	return questionWords[fields[0]] || strings.HasSuffix(kw, "?")
}
