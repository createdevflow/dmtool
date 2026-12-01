package contentideas

import (
	"sort"
	"strings"

	"backend/internal/services"
)

// RivalPage is one Google top-10 URL plus optional fetched on-page stats.
type RivalPage struct {
	Position    int    `json:"position"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Domain      string `json:"domain"`
	Description string `json:"description,omitempty"`
	WordCount   int    `json:"word_count"`
	Readability *int   `json:"readability,omitempty"`
	HasVideo    bool   `json:"has_video"`
	H1          string `json:"h1,omitempty"`
	Fetched     bool   `json:"fetched"`
	KeywordHits int    `json:"keyword_hits"`
}

// RelatedTerm is a Labs related keyword to include in the brief.
type RelatedTerm struct {
	Keyword string `json:"keyword"`
	Volume  int    `json:"volume"`
	KD      int    `json:"kd"`
}

// TemplateReports is the SEO Content Template payload.
type TemplateReports struct {
	Rivals            []RivalPage   `json:"rivals"`
	RelatedKeywords   []RelatedTerm `json:"related_keywords"`
	RecommendedLength Cell          `json:"recommended_length"`
	Readability       Cell          `json:"readability"`
	VideoUsage        Cell          `json:"video_usage"`
	BacklinkDomains   Cell          `json:"backlink_domains"`
	TitleAdvice       string        `json:"title_advice"`
	H1Advice          string        `json:"h1_advice"`
	BodyAdvice        string        `json:"body_advice"`
	Honesty           string        `json:"honesty"`
	LocationName      string        `json:"location_name"`
	Device            string        `json:"device"`
}

// TemplateVendor is the cached vendor payload.
type TemplateVendor struct {
	Keywords  []string                               `json:"keywords"`
	Device    string                                 `json:"device"`
	Related   []services.MagicKeyword                `json:"related"`
	RelatedOK bool                                   `json:"related_ok"`
	Rivals    []RivalPage                            `json:"rivals"`
	RivalsOK  bool                                   `json:"rivals_ok"`
	Overview  map[string]services.KeywordLabsMetrics `json:"overview"`
	FetchedAt string                                 `json:"fetched_at"`
}

func (v TemplateVendor) HasAnyData() bool {
	return v.RivalsOK || v.RelatedOK || len(v.Rivals) > 0
}

func TemplateHonesty() string {
	return "Rivals are the Google organic top 10 for the first target keyword (United States). Related keywords come from Labs related_keywords. Word count, readability, H1, and video are parsed only from rival pages we actually fetched. Referring domains to acquire stay Not implemented. Empty cells stay —."
}

func emptyTemplateReports(device string) TemplateReports {
	if device == "" {
		device = "desktop"
	}
	return TemplateReports{
		Rivals:            []RivalPage{},
		RelatedKeywords:   []RelatedTerm{},
		RecommendedLength: Cell{Status: "empty"},
		Readability:       Cell{Status: "empty"},
		VideoUsage:        Cell{Status: "empty"},
		BacklinkDomains:   notImplemented("Referring domains to acquire need a backlink pull per rival URL."),
		LocationName:      "United States",
		Device:            device,
		Honesty:           TemplateHonesty(),
	}
}

// BuildTemplateReports maps SERP rivals + Labs related onto the brief.
func BuildTemplateReports(v TemplateVendor, available bool) TemplateReports {
	out := emptyTemplateReports(v.Device)
	if !available {
		return out
	}
	primary := ""
	if len(v.Keywords) > 0 {
		primary = strings.ToLower(strings.TrimSpace(v.Keywords[0]))
	}
	out.Rivals = v.Rivals
	if out.Rivals == nil {
		out.Rivals = []RivalPage{}
	}
	related := []RelatedTerm{}
	seen := map[string]bool{primary: true}
	for _, item := range v.Related {
		kw := strings.ToLower(strings.TrimSpace(item.Keyword))
		if kw == "" || seen[kw] {
			continue
		}
		seen[kw] = true
		related = append(related, RelatedTerm{Keyword: kw, Volume: item.SearchVolume, KD: item.KD})
	}
	sort.Slice(related, func(i, j int) bool { return related[i].Volume > related[j].Volume })
	if len(related) > 20 {
		related = related[:20]
	}
	out.RelatedKeywords = related

	fetched := 0
	words := []int{}
	reads := []int{}
	videos := 0
	for i := range out.Rivals {
		r := &out.Rivals[i]
		if primary != "" {
			blob := strings.ToLower(r.Title + " " + r.Description + " " + r.H1)
			r.KeywordHits = strings.Count(blob, primary)
		}
		if r.Fetched && r.WordCount > 0 {
			fetched++
			words = append(words, r.WordCount)
		}
		if r.Fetched && r.Readability != nil {
			reads = append(reads, *r.Readability)
		}
		if r.HasVideo {
			videos++
		}
	}
	if len(words) > 0 {
		med := medianInt(words)
		fv := float64(med)
		out.RecommendedLength = Cell{Status: "ok", Value: &fv, Label: "median word count of fetched rivals"}
	}
	if len(reads) > 0 {
		med := medianInt(reads)
		fv := float64(med)
		out.Readability = Cell{Status: "ok", Value: &fv, Label: "median Flesch reading ease of fetched rivals"}
	}
	if fetched > 0 {
		fv := float64(videos)
		out.VideoUsage = Cell{Status: "ok", Value: &fv, Text: "", Label: "rivals with a video or YouTube embed"}
	}
	if primary != "" {
		out.TitleAdvice = "Include “" + primary + "” in the title (about 50–60 characters)."
		out.H1Advice = "Use “" + primary + "” in the H1."
		out.BodyAdvice = "Use “" + primary + "” at least once in the body."
	}
	return out
}

func medianInt(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]int{}, vals...)
	sort.Ints(cp)
	return cp[len(cp)/2]
}
