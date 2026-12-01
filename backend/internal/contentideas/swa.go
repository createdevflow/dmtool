package contentideas

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	sentenceSplit = regexp.MustCompile(`[.!?]+`)
	wordSplit     = regexp.MustCompile(`[A-Za-z0-9']+`)
	passiveHint   = regexp.MustCompile(`(?i)\b(is|are|was|were|be|been|being)\s+\w+ed\b`)
	contraction   = regexp.MustCompile(`(?i)\b\w+'(s|re|ve|ll|d|t)\b`)
)

// SWAIssue is one writing finding with an optional excerpt.
type SWAIssue struct {
	Kind     string `json:"kind"`
	Message  string `json:"message"`
	Excerpt  string `json:"excerpt,omitempty"`
	Severity string `json:"severity,omitempty"`
}

// KeywordUse is how often a target or recommended term appears.
type KeywordUse struct {
	Keyword string `json:"keyword"`
	Count   int    `json:"count"`
	Stuff   bool   `json:"stuff"`
}

// SWAScore is computed from the document text. Originality stays unimplemented.
type SWAScore struct {
	Overall           *float64     `json:"overall,omitempty"`
	Readability       *float64     `json:"readability,omitempty"`
	ReadabilityTarget *float64     `json:"readability_target,omitempty"`
	SEO               *float64     `json:"seo,omitempty"`
	Tone              string       `json:"tone"`
	ToneTarget        string       `json:"tone_target"`
	Originality       Cell         `json:"originality"`
	WordCount         int          `json:"word_count"`
	WordTarget        *int         `json:"word_target,omitempty"`
	TitleIssues       []SWAIssue   `json:"title_issues"`
	ContentIssues     []SWAIssue   `json:"content_issues"`
	TargetKeywords    []KeywordUse `json:"target_keywords"`
	Recommended       []KeywordUse `json:"recommended_keywords"`
	AltIssues         []SWAIssue   `json:"alt_issues"`
	LinkIssues        []SWAIssue   `json:"link_issues"`
	Filler            []string     `json:"filler"`
	Honesty           string       `json:"honesty"`
}

func SWAHonesty() string {
	return "Readability is Flesch reading ease of this text. SEO checks count the keywords you entered. Tone is a contraction and sentence-length heuristic, not Semrush’s model. Originality / Copyleaks stays Not implemented. Empty cells stay —."
}

var fillerPhrases = []string{
	"in order to", "due to the fact", "at the end of the day", "needless to say",
	"it goes without saying", "in today's world", "a lot of", "very unique",
}

// ScoreDocument grades title+body against target keywords and optional template recs.
func ScoreDocument(title, body string, targets, recommended []string, wordTarget, readTarget *int, toneTarget string) SWAScore {
	text := strings.TrimSpace(title + "\n" + body)
	words := wordSplit.FindAllString(text, -1)
	wc := len(words)
	out := SWAScore{
		Originality:   notImplemented("Copyleaks plagiarism checker is not connected."),
		WordCount:     wc,
		WordTarget:    wordTarget,
		TitleIssues:   []SWAIssue{},
		ContentIssues: []SWAIssue{},
		AltIssues:     []SWAIssue{},
		LinkIssues:    []SWAIssue{},
		Filler:        []string{},
		ToneTarget:    toneTarget,
		Honesty:       SWAHonesty(),
	}
	if readTarget != nil {
		fv := float64(*readTarget)
		out.ReadabilityTarget = &fv
	}

	flesch := fleschEase(text)
	out.Readability = &flesch

	lowerTitle := strings.ToLower(title)
	if title == "" {
		out.TitleIssues = append(out.TitleIssues, SWAIssue{Kind: "title", Message: "Add a title.", Severity: "warn"})
	} else if len(title) > 60 {
		out.TitleIssues = append(out.TitleIssues, SWAIssue{Kind: "title_length", Message: "Title is longer than 60 characters.", Severity: "warn"})
	}

	paras := strings.Split(body, "\n")
	for _, p := range paras {
		pw := wordSplit.FindAllString(p, -1)
		if len(pw) > 150 {
			out.ContentIssues = append(out.ContentIssues, SWAIssue{Kind: "long_paragraph", Message: "Paragraph is longer than 150 words.", Excerpt: clip(p, 80), Severity: "warn"})
		}
	}
	for _, s := range sentenceSplit.Split(body, -1) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		sw := wordSplit.FindAllString(s, -1)
		if len(sw) > 25 {
			out.ContentIssues = append(out.ContentIssues, SWAIssue{Kind: "hard_sentence", Message: "Sentence is longer than 25 words.", Excerpt: clip(s, 80), Severity: "info"})
		}
		if passiveHint.MatchString(s) {
			out.ContentIssues = append(out.ContentIssues, SWAIssue{Kind: "passive", Message: "Possible passive voice.", Excerpt: clip(s, 80), Severity: "info"})
		}
	}

	blob := strings.ToLower(text)
	targetHits := 0
	for _, kw := range cleanTerms(targets) {
		n := strings.Count(blob, kw)
		stuff := false
		if wc > 0 && float64(n)*float64(len(strings.Fields(kw)))/float64(wc) > 0.03 && n > 3 {
			stuff = true
		}
		out.TargetKeywords = append(out.TargetKeywords, KeywordUse{Keyword: kw, Count: n, Stuff: stuff})
		if n > 0 {
			targetHits++
		}
		if title != "" && !strings.Contains(lowerTitle, kw) && n == 0 {
			out.TitleIssues = append(out.TitleIssues, SWAIssue{Kind: "title_keyword", Message: "Title does not include “" + kw + "”.", Severity: "info"})
		}
	}
	recHits := 0
	for _, kw := range cleanTerms(recommended) {
		n := strings.Count(blob, kw)
		out.Recommended = append(out.Recommended, KeywordUse{Keyword: kw, Count: n})
		if n > 0 {
			recHits++
		}
	}

	imgRe := regexp.MustCompile(`(?i)<img\b[^>]*>`)
	for _, img := range imgRe.FindAllString(body, -1) {
		if !regexp.MustCompile(`(?i)\balt=`).MatchString(img) {
			out.AltIssues = append(out.AltIssues, SWAIssue{Kind: "alt", Message: "Image is missing an alt attribute.", Severity: "warn"})
		}
	}
	linkRe := regexp.MustCompile(`(?i)<a\b[^>]*href=`)
	if n := len(linkRe.FindAllString(body, -1)); n > 20 {
		out.LinkIssues = append(out.LinkIssues, SWAIssue{Kind: "too_many_links", Message: "This draft has more than 20 links.", Severity: "info"})
	}

	for _, f := range fillerPhrases {
		if strings.Contains(blob, f) {
			out.Filler = append(out.Filler, f)
		}
	}

	out.Tone = guessTone(text, wc)

	seo := 5.0
	if len(targets) > 0 {
		seo = 3 + 7*float64(targetHits)/float64(len(targets))
		if seo > 10 {
			seo = 10
		}
	}
	if len(recommended) > 0 {
		seo = (seo + 3 + 7*float64(recHits)/float64(len(recommended))) / 2
	}
	out.SEO = &seo

	readScore := fleschToTen(flesch, readTarget)
	toneScore := 8.0
	if toneTarget != "" && !strings.EqualFold(toneTarget, out.Tone) && toneTarget != "neutral" {
		toneScore = 6
	}
	overall := (readScore + seo + toneScore) / 3
	out.Overall = &overall
	return out
}

func cleanTerms(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func fleschEase(text string) float64 {
	words := wordSplit.FindAllString(text, -1)
	sents := 0
	for _, s := range sentenceSplit.Split(text, -1) {
		if strings.TrimSpace(s) != "" {
			sents++
		}
	}
	if len(words) == 0 || sents == 0 {
		return 0
	}
	syl := 0
	for _, w := range words {
		syl += countSyllables(w)
	}
	return 206.835 - 1.015*(float64(len(words))/float64(sents)) - 84.6*(float64(syl)/float64(len(words)))
}

func countSyllables(word string) int {
	w := strings.ToLower(word)
	n := 0
	prevV := false
	for _, r := range w {
		v := strings.ContainsRune("aeiouy", r)
		if v && !prevV {
			n++
		}
		prevV = v
	}
	if strings.HasSuffix(w, "e") && n > 1 {
		n--
	}
	if n < 1 {
		n = 1
	}
	return n
}

func fleschToTen(flesch float64, target *int) float64 {
	want := 60.0
	if target != nil {
		want = float64(*target)
	}
	diff := flesch - want
	if diff < 0 {
		diff = -diff
	}
	score := 10 - diff/10
	if score < 1 {
		score = 1
	}
	if score > 10 {
		score = 10
	}
	return score
}

func guessTone(text string, wc int) string {
	if wc == 0 {
		return "neutral"
	}
	c := len(contraction.FindAllString(text, -1))
	sents := 0
	long := 0
	for _, s := range sentenceSplit.Split(text, -1) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		sents++
		if len(wordSplit.FindAllString(s, -1)) > 22 {
			long++
		}
	}
	ratio := float64(c) / float64(wc)
	formalMarks := 0
	for _, r := range text {
		if unicode.Is(unicode.Latin, r) && unicode.IsUpper(r) {
			// ignore
		}
	}
	_ = formalMarks
	if ratio > 0.04 {
		return "somewhat casual"
	}
	if ratio > 0.02 {
		return "neutral"
	}
	if sents > 0 && float64(long)/float64(sents) > 0.4 {
		return "somewhat formal"
	}
	if ratio < 0.005 {
		return "somewhat formal"
	}
	return "neutral"
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// CountWords returns the number of word tokens in text.
func CountWords(text string) int {
	return len(wordSplit.FindAllString(text, -1))
}
