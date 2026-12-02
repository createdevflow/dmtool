package sensor

import (
	"strings"

	"backend/internal/positiontracking"
)

// Cell is an honest metric cell. Empty stays —. Invented Sensor scores use not_implemented.
type Cell struct {
	Value  *float64 `json:"value,omitempty"`
	Text   string   `json:"text,omitempty"`
	Status string   `json:"status"`
	Label  string   `json:"label,omitempty"`
	Hint   string   `json:"hint,omitempty"`
}

func notImplemented(hint string) Cell {
	return Cell{Status: "not_implemented", Label: "Not implemented", Hint: hint}
}

func emptyCell() Cell { return Cell{Status: "empty"} }

func numCell(ok bool, n float64) Cell {
	if !ok {
		return emptyCell()
	}
	v := n
	return Cell{Status: "ok", Value: &v}
}

func intCell(ok bool, n int) Cell {
	return numCell(ok, float64(n))
}

func textCell(ok bool, s string) Cell {
	if !ok || strings.TrimSpace(s) == "" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

// KeywordRow is one tracked keyword from the Position Tracking snapshot.
type KeywordRow struct {
	Keyword      string   `json:"keyword"`
	Position     int      `json:"position"`
	URL          string   `json:"url,omitempty"`
	SERPFeatures []string `json:"serp_features,omitempty"`
	Change       Cell     `json:"change"`
	OK           bool     `json:"ok"`
}

// PersonalReport is the Sensor Personal Score analog from this account's campaign.
type PersonalReport struct {
	Score        Cell           `json:"score"`
	Tracked      Cell           `json:"tracked"`
	Ranked       Cell           `json:"ranked"`
	AvgPosition  Cell           `json:"avg_position"`
	Visibility   Cell           `json:"visibility"`
	Buckets      map[string]int `json:"buckets"`
	SERPFeatures []string       `json:"serp_features"`
	Keywords     []KeywordRow   `json:"keywords"`
	History      Cell           `json:"history"`
	Source       string         `json:"source,omitempty"`
}

// Reports is the Sensor analog payload.
type Reports struct {
	MarketScore    Cell           `json:"market_score"`
	MarketGraph    Cell           `json:"market_graph"`
	Categories     Cell           `json:"categories"`
	OtherCountries Cell           `json:"other_countries"`
	Deviations     Cell           `json:"deviations"`
	WinnersLosers  Cell           `json:"winners_losers"`
	Personal       PersonalReport `json:"personal"`
	Honesty        string         `json:"honesty"`
}

// Honesty explains what this page is.
func Honesty() string {
	return "Market Sensor 0–10 is Semrush proprietary (Levenshtein on their fixed keyword sample). We do not invent that number. Personal figures are from this project's latest Position Tracking snapshot (United States). Day-over-day winners, losers, deviations, and other country databases stay Not implemented. Empty cells stay —."
}

func emptyReports(limits Limits) Reports {
	return Reports{
		MarketScore:    notImplemented("Semrush Sensor 0–10 uses Semrush’s fixed sample. DataForSEO has no Sensor feed."),
		MarketGraph:    notImplemented("30-day market Sensor graph is Semrush-only."),
		Categories:     notImplemented("Category Sensor scores are Semrush-only."),
		OtherCountries: notImplemented("This replica is United States only. UK, DE, IT, ES, FR, AU, JP, and Baidu Sensor feeds are not connected."),
		Deviations:     notImplemented("Market deviations need Semrush’s sample. We do not run Historical SERPs to fake them."),
		WinnersLosers:  notImplemented("Market winners and losers are Semrush-only. Campaign history is not archived yet, so Personal winners stay empty."),
		Personal: PersonalReport{
			Score:        notImplemented("Personal Score 0–10 is Semrush’s movement composite. We show snapshot ranks instead and do not invent that score."),
			Tracked:      emptyCell(),
			Ranked:       emptyCell(),
			AvgPosition:  emptyCell(),
			Visibility:   emptyCell(),
			Buckets:      map[string]int{},
			SERPFeatures: []string{},
			Keywords:     []KeywordRow{},
			History:      notImplemented("Only the latest Position Tracking lookup is stored."),
		},
		Honesty: Honesty(),
	}
}

// BuildReports maps a Position Tracking snapshot into honest Sensor analog cells.
func BuildReports(limits Limits, snap positiontracking.Snapshot, hasCampaign bool) Reports {
	out := emptyReports(limits)
	if !hasCampaign {
		return out
	}
	if snap.Keywords == nil {
		snap.Keywords = []positiontracking.KeywordRow{}
	}
	ranked := 0
	sumPos := 0.0
	sumVis := 0.0
	top3, top10, top30, beyond := 0, 0, 0, 0
	featSeen := map[string]bool{}
	feats := []string{}
	rows := make([]KeywordRow, 0, len(snap.Keywords))
	for _, kw := range snap.Keywords {
		row := KeywordRow{
			Keyword:      kw.Keyword,
			Position:     kw.Position,
			URL:          kw.URL,
			SERPFeatures: kw.SERPFeatures,
			Change:       emptyCell(),
			OK:           kw.OK,
		}
		if kw.Position > 0 {
			ranked++
			sumPos += float64(kw.Position)
			vis := 100.0 - float64(kw.Position)
			if vis < 0 {
				vis = 0
			}
			sumVis += vis
			switch {
			case kw.Position <= 3:
				top3++
			case kw.Position <= 10:
				top10++
			case kw.Position <= 30:
				top30++
			default:
				beyond++
			}
		}
		for _, f := range kw.SERPFeatures {
			s := strings.TrimSpace(f)
			if s == "" || featSeen[s] {
				continue
			}
			featSeen[s] = true
			feats = append(feats, s)
		}
		rows = append(rows, row)
		if limits.ResultsPerReport > 0 && len(rows) >= limits.ResultsPerReport {
			break
		}
	}
	out.Personal.Tracked = intCell(true, len(snap.Keywords))
	out.Personal.Ranked = intCell(true, ranked)
	if ranked > 0 {
		out.Personal.AvgPosition = numCell(true, sumPos/float64(ranked))
		out.Personal.Visibility = numCell(true, sumVis/float64(ranked))
	}
	out.Personal.Buckets = map[string]int{"top3": top3, "top10": top10, "top30": top30, "beyond": beyond}
	out.Personal.SERPFeatures = feats
	out.Personal.Keywords = rows
	out.Personal.Source = snap.Source
	return out
}
