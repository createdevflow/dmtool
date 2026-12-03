package contenttoolkit

import (
	"strconv"
	"strings"

	"backend/internal/contentideas"
	"backend/internal/services"
)

type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

type KeywordRow struct {
	Keyword string `json:"keyword"`
	Volume  int    `json:"volume"`
	KD      int    `json:"kd"`
	Intent  string `json:"intent"`
}

type TitleIdea struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Domain   string `json:"domain"`
	Position int    `json:"position"`
}

type TopicCard struct {
	Key         string       `json:"key"`
	Label       string       `json:"label"`
	KeywordN    int          `json:"keyword_n"`
	Volume      int          `json:"volume"`
	AvgKD       *int         `json:"avg_kd,omitempty"`
	Intent      string       `json:"intent"`
	Keywords    []KeywordRow `json:"keywords"`
	Titles      []TitleIdea  `json:"titles"`
	WhyWorks    Cell         `json:"why_works"`
	Opportunity Cell         `json:"opportunity"`
}

type TopicFinderReports struct {
	KeywordCount Cell        `json:"keyword_count"`
	TotalVolume  Cell        `json:"total_volume"`
	AvgKD        Cell        `json:"avg_kd"`
	Intent       Cell        `json:"intent"`
	Topics       []TopicCard `json:"topics"`
	Titles       []TitleIdea `json:"titles"`
	Rotation     Cell        `json:"rotation"`
	LocationName string      `json:"location_name"`
	LanguageCode string      `json:"language_code"`
	Honesty      string      `json:"honesty"`
}

type BriefReports struct {
	Rivals       []TitleIdea  `json:"rivals"`
	Secondary    []KeywordRow `json:"secondary"`
	Outline      []string     `json:"outline"`
	WordCount    Cell         `json:"word_count"`
	Meta         Cell         `json:"meta"`
	LocationName string       `json:"location_name"`
	LanguageCode string       `json:"language_code"`
	Honesty      string       `json:"honesty"`
}

type OptimizerCheck struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
	Hint   string `json:"hint,omitempty"`
}

type OptimizerReports struct {
	ContentScore Cell             `json:"content_score"`
	WordCount    Cell             `json:"word_count"`
	Readability  Cell             `json:"readability"`
	Keywords     []KeywordRow     `json:"keywords"`
	SEO          []OptimizerCheck `json:"seo"`
	AISEO        []OptimizerCheck `json:"ai_seo"`
	Honesty      string           `json:"honesty"`
}

// ToolkitVendor is the cached DataForSEO payload for Topic Finder and SEO Brief.
type ToolkitVendor struct {
	Seed         string                    `json:"seed"`
	Related      []services.RelatedKeyword `json:"related"`
	RelatedOK    bool                      `json:"related_ok"`
	RelatedError string                    `json:"related_error,omitempty"`
	Items        []services.SERPItem       `json:"items"`
	SERPOK       bool                      `json:"serp_ok"`
	SERPError    string                    `json:"serp_error,omitempty"`
	FetchedAt    string                    `json:"fetched_at"`
}

func (v ToolkitVendor) HasAnyData() bool {
	return v.RelatedOK || v.SERPOK
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func emptyCell() Cell {
	return Cell{Status: "empty"}
}

func numCell(n int) Cell {
	v := float64(n)
	return Cell{Status: "ok", Value: &v}
}

func textCell(s string) Cell {
	if strings.TrimSpace(s) == "" || s == "unknown" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

func TopicHonesty(limits Limits) string {
	return "Topics are leftover-word groups from DataForSEO Labs related keywords (Google United States). Title ideas are organic titles from a depth-10 Google SERP for the seed. Why this topic works, Topic Rotation, and Semrush opportunity labels (low-hanging fruit / niche domination / balanced growth) stay Not implemented. Intent is a query-text guess, not Semrush's classifier. Empty cells stay —. " +
		limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) + " Content Toolkit searches per day."
}

func BriefHonesty(limits Limits) string {
	return "Rivals are the depth-10 Google organic results for the seed (United States). Secondary keywords are Labs related rows. The outline is those rival titles, not a heading extractor from competitor HTML. Suggested word count and AI meta stay Not implemented. Empty cells stay —. " +
		limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) + " Content Toolkit searches per day."
}

func OptimizerHonesty() string {
	return "Content Score is Semrush's unified 0–100 and stays Not implemented. Word count and keyword hits are counted from the pasted text. Readability is Flesch reading ease of this text. AI SEO (authorship, Q&A formatting, summaries) stays Not implemented. URL import, WordPress, Google Docs, Canva, and Unsplash stay Not implemented. Empty cells stay —."
}

func BuildTopicFinder(limits Limits, v ToolkitVendor, available bool) TopicFinderReports {
	out := TopicFinderReports{
		KeywordCount: emptyCell(),
		TotalVolume:  emptyCell(),
		AvgKD:        emptyCell(),
		Intent:       emptyCell(),
		Topics:       []TopicCard{},
		Titles:       []TitleIdea{},
		Rotation:     notImplemented("Topic Rotation weekly refresh needs Semrush's saved topic lists."),
		LocationName: services.DataForSEOLocationName,
		LanguageCode: services.DataForSEOLanguage,
		Honesty:      TopicHonesty(limits),
	}
	if !available {
		return out
	}
	titles := titlesFromSERP(v.Items, limits.ResultsPerReport)
	out.Titles = titles
	rows := relatedRows(v.Related, limits.ResultsPerReport)
	cards := groupTopics(v.Seed, rows, titles, limits.ResultsPerReport)
	out.Topics = cards
	kwN, vol, kdSum, kdN := 0, 0, 0, 0
	for _, c := range cards {
		kwN += c.KeywordN
		vol += c.Volume
		if c.AvgKD != nil {
			kdSum += *c.AvgKD
			kdN++
		}
	}
	if kwN > 0 {
		out.KeywordCount = numCell(kwN)
	}
	if vol > 0 {
		out.TotalVolume = numCell(vol)
	}
	if kdN > 0 {
		out.AvgKD = numCell(kdSum / kdN)
	}
	intent := services.GuessSearchIntent(v.Seed)
	if intent != "" && intent != "unknown" {
		out.Intent = textCell(intent)
	}
	return out
}

func BuildBrief(limits Limits, v ToolkitVendor, available bool) BriefReports {
	out := BriefReports{
		Rivals:       []TitleIdea{},
		Secondary:    []KeywordRow{},
		Outline:      []string{},
		WordCount:    notImplemented("Suggested word count needs competitor page bodies. We do not invent a length."),
		Meta:         notImplemented("AI meta descriptions need a funded LLM rewrite. Semrush's generator is not connected."),
		LocationName: services.DataForSEOLocationName,
		LanguageCode: services.DataForSEOLanguage,
		Honesty:      BriefHonesty(limits),
	}
	if !available {
		return out
	}
	out.Rivals = titlesFromSERP(v.Items, limits.ResultsPerReport)
	out.Secondary = relatedRows(v.Related, limits.ResultsPerReport)
	for _, t := range out.Rivals {
		if strings.TrimSpace(t.Title) != "" {
			out.Outline = append(out.Outline, t.Title)
		}
	}
	return out
}

func BuildOptimizer(title, body string, targets []string) OptimizerReports {
	score := contentideas.ScoreDocument(title, body, targets, nil, nil, nil, "")
	out := OptimizerReports{
		ContentScore: notImplemented("Semrush Content Score is a proprietary 0–100. We do not invent it."),
		WordCount:    emptyCell(),
		Readability:  emptyCell(),
		Keywords:     []KeywordRow{},
		SEO:          []OptimizerCheck{},
		AISEO: []OptimizerCheck{
			{Key: "authorship", Label: "Authorship credentials", Status: "not_implemented", Hint: "Semrush AI SEO authorship is not connected."},
			{Key: "qa", Label: "Q&A formatting", Status: "not_implemented", Hint: "Semrush AI SEO Q&A checks are not connected."},
			{Key: "summary", Label: "Structural summaries", Status: "not_implemented", Hint: "Semrush AI SEO summaries are not connected."},
		},
		Honesty: OptimizerHonesty(),
	}
	if score.WordCount > 0 {
		out.WordCount = numCell(score.WordCount)
		if score.Readability != nil {
			out.Readability = Cell{Status: "ok", Value: score.Readability, Text: "Flesch"}
		}
	}
	for _, k := range score.TargetKeywords {
		out.Keywords = append(out.Keywords, KeywordRow{Keyword: k.Keyword, Volume: k.Count})
	}
	for _, issue := range score.TitleIssues {
		out.SEO = append(out.SEO, OptimizerCheck{Key: issue.Kind, Label: "Title", Status: "ok", Detail: issue.Message})
	}
	for _, issue := range score.ContentIssues {
		out.SEO = append(out.SEO, OptimizerCheck{Key: issue.Kind, Label: "Content", Status: "ok", Detail: issue.Message})
	}
	return out
}

func titlesFromSERP(items []services.SERPItem, limit int) []TitleIdea {
	out := []TitleIdea{}
	for _, it := range items {
		if strings.ToLower(it.Type) != "" && strings.ToLower(it.Type) != "organic" {
			continue
		}
		if strings.TrimSpace(it.Title) == "" {
			continue
		}
		pos := it.RankAbsolute
		if pos == 0 {
			pos = it.RankGroup
		}
		out = append(out, TitleIdea{Title: it.Title, URL: it.URL, Domain: it.Domain, Position: pos})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func relatedRows(related []services.RelatedKeyword, limit int) []KeywordRow {
	out := []KeywordRow{}
	for _, r := range related {
		kw := strings.TrimSpace(r.Keyword)
		if kw == "" {
			continue
		}
		out = append(out, KeywordRow{
			Keyword: kw,
			Volume:  r.SearchVolume,
			KD:      r.KD,
			Intent:  services.GuessSearchIntent(kw),
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func groupTopics(seed string, rows []KeywordRow, titles []TitleIdea, limit int) []TopicCard {
	type acc struct {
		card  *TopicCard
		kdSum int
		kdN   int
	}
	groups := map[string]*acc{}
	order := []string{}
	seed = strings.ToLower(strings.TrimSpace(seed))
	for _, row := range rows {
		key := leftoverKey(seed, row.Keyword)
		a := groups[key]
		if a == nil {
			card := &TopicCard{
				Key:         key,
				Label:       key,
				Intent:      services.GuessSearchIntent(row.Keyword),
				Keywords:    []KeywordRow{},
				Titles:      []TitleIdea{},
				WhyWorks:    notImplemented("Semrush writes this blurb from their topic index. We do not invent it."),
				Opportunity: notImplemented("Low-hanging fruit / niche domination / balanced growth are Semrush labels."),
			}
			a = &acc{card: card}
			groups[key] = a
			order = append(order, key)
		}
		a.card.KeywordN++
		a.card.Volume += row.Volume
		a.card.Keywords = append(a.card.Keywords, row)
		if row.KD > 0 {
			a.kdSum += row.KD
			a.kdN++
		}
	}
	out := []TopicCard{}
	for _, key := range order {
		a := groups[key]
		if a.kdN > 0 {
			avg := a.kdSum / a.kdN
			a.card.AvgKD = &avg
		}
		for _, t := range titles {
			if strings.Contains(strings.ToLower(t.Title), key) {
				a.card.Titles = append(a.card.Titles, t)
			}
		}
		out = append(out, *a.card)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func leftoverKey(seed, kw string) string {
	seedSet := map[string]bool{}
	for _, p := range strings.Fields(strings.ToLower(seed)) {
		seedSet[p] = true
	}
	for _, w := range strings.Fields(strings.ToLower(kw)) {
		w = strings.Trim(w, ".,!?;:\"'")
		if !seedSet[w] && len(w) > 2 {
			return w
		}
	}
	if seed != "" {
		return seed
	}
	return "related"
}
