package aivisibility

import (
	"strconv"

	"backend/internal/services"
)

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

type TopicRow struct {
	Keyword string `json:"keyword"`
	Volume  int    `json:"volume"`
	KD      int    `json:"kd"`
	Source  string `json:"source"`
}

type MentionRow struct {
	Domain         string `json:"domain"`
	Mentions       int    `json:"mentions"`
	AISearchVolume int    `json:"ai_search_volume"`
}

type PromptReports struct {
	TopicVolume     Cell         `json:"topic_volume"`
	TopicDifficulty Cell         `json:"topic_difficulty"`
	BrandsMentioned Cell         `json:"brands_mentioned"`
	Intent          Cell         `json:"intent"`
	Trend           []TrendPoint `json:"trend"`
	Topics          []TopicRow   `json:"topics"`
	Brands          []MentionRow `json:"brands"`
	Sources         []MentionRow `json:"sources"`
	LocationName    string       `json:"location_name"`
	LanguageCode    string       `json:"language_code"`
	Honesty         string       `json:"honesty"`
}

type BrandReports struct {
	Mentions     Cell         `json:"mentions"`
	Citations    Cell         `json:"citations"`
	ShareOfVoice Cell         `json:"share_of_voice"`
	Sentiment    Cell         `json:"sentiment"`
	Perception   Cell         `json:"perception"`
	Questions    Cell         `json:"questions"`
	CitedSources []MentionRow `json:"cited_sources"`
	LocationName string       `json:"location_name"`
	LanguageCode string       `json:"language_code"`
	Honesty      string       `json:"honesty"`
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

// BuildPromptReports maps DataForSEO Prompt Research onto Semrush-style cells.
// Topic Difficulty, AI intent, and Semrush Topic Volume stay Not implemented.
func BuildPromptReports(limits Limits, result services.PromptResearchResult, available bool) PromptReports {
	rep := PromptReports{
		TopicVolume:     emptyCell(),
		TopicDifficulty: notImplemented("Semrush Topic Difficulty is not computed. DataForSEO has no 0–100 topic difficulty feed."),
		BrandsMentioned: emptyCell(),
		Intent:          notImplemented("Semrush AI prompt intent is not connected."),
		Trend:           []TrendPoint{},
		Topics:          []TopicRow{},
		Brands:          []MentionRow{},
		Sources:         []MentionRow{},
		LocationName:    result.LocationName,
		LanguageCode:    result.LanguageCode,
		Honesty: "DataForSEO AI keyword volume and LLM Mentions for Google AI Overviews and ChatGPT (United States, English). " +
			"Related rows are Labs Google volume, not Semrush AI Topic Volume. Topic Difficulty stays Not implemented. Empty cells stay —. " +
			limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) + " Prompt Research searches per day.",
	}
	if result.LocationName == "" {
		rep.LocationName = "United States"
	}
	if result.LanguageCode == "" {
		rep.LanguageCode = "en"
	}
	if !available {
		return rep
	}
	if result.VolumeOK {
		rep.TopicVolume = numCell(result.Volume)
		for _, p := range result.Monthly {
			rep.Trend = append(rep.Trend, TrendPoint{Year: p.Year, Month: p.Month, Volume: p.AISearchVolume})
		}
	}
	capN := limits.ResultsPerReport
	if capN <= 0 {
		capN = 10
	}
	if result.RelatedOK {
		for i, row := range result.Related {
			if i >= capN {
				break
			}
			rep.Topics = append(rep.Topics, TopicRow{
				Keyword: row.Keyword,
				Volume:  row.SearchVolume,
				KD:      row.KD,
				Source:  "labs",
			})
		}
	}
	if result.MentionsOK {
		n := len(result.Mentions.Brands)
		if n == 0 {
			n = len(result.Mentions.Sources)
		}
		rep.BrandsMentioned = numCell(n)
		for i, b := range result.Mentions.Brands {
			if i >= capN {
				break
			}
			rep.Brands = append(rep.Brands, MentionRow{Domain: b.Title, Mentions: b.Mentions, AISearchVolume: b.AISearchVolume})
		}
		for i, s := range result.Mentions.Sources {
			if i >= capN {
				break
			}
			rep.Sources = append(rep.Sources, MentionRow{Domain: s.Domain, Mentions: s.Mentions, AISearchVolume: s.AISearchVolume})
		}
	}
	return rep
}

// BuildBrandReports maps a cached AI Visibility lookup onto Brand Performance
// cells. Share of Voice, sentiment, Perception, and Questions stay Not implemented.
func BuildBrandReports(limits Limits, result services.AIVisibilityResult, available bool) BrandReports {
	rep := BrandReports{
		Mentions:     emptyCell(),
		Citations:    emptyCell(),
		ShareOfVoice: notImplemented("Semrush Share of Voice needs their Brand Performance database. DataForSEO has no SOV feed."),
		Sentiment:    notImplemented("LLM sentiment is not connected."),
		Perception:   notImplemented("Perception trends need Semrush weekly synthetic prompts."),
		Questions:    notImplemented("The Questions report needs Semrush prompt-level Brand Performance data."),
		CitedSources: []MentionRow{},
		LocationName: result.LocationName,
		LanguageCode: result.LanguageCode,
		Honesty: "Mention and citation counts reuse DataForSEO LLM Mentions (Google AI Overviews and ChatGPT, United States, English). " +
			"Share of Voice, sentiment, Perception, and Questions stay Not implemented. Empty cells stay —. " +
			limits.PlanLabel + " plan: " + strconv.Itoa(limits.RequestsPerDay) + " Brand Performance lookups per day.",
	}
	if result.LocationName == "" {
		rep.LocationName = "United States"
	}
	if result.LanguageCode == "" {
		rep.LanguageCode = "en"
	}
	if !available {
		return rep
	}
	if result.MentionsOK {
		rep.Mentions = numCell(result.Mentions.Mentions)
	}
	if result.CitationsOK {
		rep.Citations = numCell(result.Citations.Mentions)
		capN := limits.ResultsPerReport
		if capN <= 0 {
			capN = 10
		}
		for i, s := range result.Citations.Sources {
			if i >= capN {
				break
			}
			rep.CitedSources = append(rep.CitedSources, MentionRow{Domain: s.Domain, Mentions: s.Mentions, AISearchVolume: s.AISearchVolume})
		}
	}
	return rep
}
