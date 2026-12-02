package domainrank

import (
	"sort"
	"strings"

	"backend/internal/services"
)

// Cell is an honest metric cell. Empty stays —. Semrush Rank ordinal stays not_implemented.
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

func intCell(ok bool, n int) Cell { return numCell(ok, float64(n)) }

func textCell(ok bool, s string) Cell {
	if !ok || strings.TrimSpace(s) == "" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

// RankRow is one domain in a user-supplied list, ranked by Labs ETV.
type RankRow struct {
	Domain       string  `json:"domain"`
	ListRank     int     `json:"list_rank"`
	OrganicETV   float64 `json:"organic_etv"`
	OrganicCount int     `json:"organic_count"`
	PaidETV      float64 `json:"paid_etv"`
	PaidCount    int     `json:"paid_count"`
	TrafficCost  float64 `json:"traffic_cost"`
	IsNew        int     `json:"is_new"`
	IsUp         int     `json:"is_up"`
	IsDown       int     `json:"is_down"`
	IsLost       int     `json:"is_lost"`
	OrganicOK    bool    `json:"organic_ok"`
	Cached       bool    `json:"cached"`
}

// Overview is the metric strip for the looked-up domain.
type Overview struct {
	OrganicETV   Cell `json:"organic_etv"`
	OrganicCount Cell `json:"organic_count"`
	PaidETV      Cell `json:"paid_etv"`
	PaidCount    Cell `json:"paid_count"`
	TrafficCost  Cell `json:"traffic_cost"`
	IsNew        Cell `json:"is_new"`
	IsUp         Cell `json:"is_up"`
	IsDown       Cell `json:"is_down"`
	IsLost       Cell `json:"is_lost"`
}

// Reports is the Domain Rank payload.
type Reports struct {
	SemrushRank       Cell      `json:"semrush_rank"`
	Authority         Cell      `json:"authority_score"`
	MozDA             Cell      `json:"moz_da"`
	Visits            Cell      `json:"monthly_visits"`
	Overview          Overview  `json:"overview"`
	Rows              []RankRow `json:"rows"`
	Competitors       []RankRow `json:"competitors"`
	History           Cell      `json:"history"`
	GlobalLeaderboard Cell      `json:"global_leaderboard"`
	Honesty           string    `json:"honesty"`
}

// Honesty explains what this page is.
func Honesty() string {
	return "This is DataForSEO Labs estimated traffic (ETV) for Google United States, not Semrush Rank. Semrush Rank is a global ordinal of all domains; DataForSEO has no top-N list, so that number stays Not implemented. List rank is order among the domains you entered, sorted by Labs ETV. Authority Score, Moz DA, and Traffic & Market visits stay Not implemented. Empty cells stay —."
}

func emptyReports(_ Limits) Reports {
	return Reports{
		SemrushRank: notImplemented("Semrush Rank is a global ordinal. DataForSEO has no all-domain leaderboard."),
		Authority:   notImplemented("Authority Score is Semrush proprietary."),
		MozDA:       notImplemented("Moz Domain Authority is not provided."),
		Visits:      notImplemented("Monthly visits come from Traffic & Market, which we do not ship."),
		Overview: Overview{
			OrganicETV: emptyCell(), OrganicCount: emptyCell(), PaidETV: emptyCell(), PaidCount: emptyCell(),
			TrafficCost: emptyCell(), IsNew: emptyCell(), IsUp: emptyCell(), IsDown: emptyCell(), IsLost: emptyCell(),
		},
		Rows:              []RankRow{},
		Competitors:       []RankRow{},
		History:           notImplemented("Semrush Rank history from January 2012 is not connected."),
		GlobalLeaderboard: notImplemented("A leaderboard of all domains by organic traffic is Semrush-only."),
		Honesty:           Honesty(),
	}
}

// Snapshot is one domain's Labs overview used to build rank rows.
type Snapshot struct {
	Domain      string
	Organic     services.OrganicOverview
	OrganicOK   bool
	Competitors []services.CompetitorDomain
	Cached      bool
}

// BuildReports maps Labs overviews into honest Domain Rank cells.
func BuildReports(limits Limits, primary Snapshot, list []Snapshot, hasData bool) Reports {
	out := emptyReports(limits)
	if !hasData {
		return out
	}
	if primary.OrganicOK {
		o := primary.Organic
		out.Overview.OrganicETV = numCell(true, o.ETV)
		out.Overview.OrganicCount = intCell(true, o.Count)
		out.Overview.PaidETV = numCell(true, o.PaidETV)
		out.Overview.PaidCount = intCell(true, o.PaidCount)
		out.Overview.TrafficCost = numCell(true, o.TrafficCost)
		out.Overview.IsNew = intCell(true, o.IsNew)
		out.Overview.IsUp = intCell(true, o.IsUp)
		out.Overview.IsDown = intCell(true, o.IsDown)
		out.Overview.IsLost = intCell(true, o.IsLost)
	}
	rows := make([]RankRow, 0, len(list))
	seen := map[string]bool{}
	for _, s := range list {
		host := strings.ToLower(strings.TrimSpace(s.Domain))
		if host == "" || seen[host] {
			continue
		}
		seen[host] = true
		rows = append(rows, snapshotRow(s))
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].OrganicETV == rows[j].OrganicETV {
			return rows[i].Domain < rows[j].Domain
		}
		return rows[i].OrganicETV > rows[j].OrganicETV
	})
	capN := limits.ResultsPerReport
	if capN > 0 && len(rows) > capN {
		rows = rows[:capN]
	}
	for i := range rows {
		rows[i].ListRank = i + 1
	}
	out.Rows = rows

	comps := make([]RankRow, 0, len(primary.Competitors)+1)
	if primary.Domain != "" {
		comps = append(comps, snapshotRow(primary))
	}
	for _, c := range primary.Competitors {
		comps = append(comps, RankRow{
			Domain:       c.Domain,
			OrganicETV:   c.OrganicETV,
			OrganicCount: c.OrganicCount,
			OrganicOK:    c.Domain != "",
		})
	}
	sort.SliceStable(comps, func(i, j int) bool {
		if comps[i].OrganicETV == comps[j].OrganicETV {
			return comps[i].Domain < comps[j].Domain
		}
		return comps[i].OrganicETV > comps[j].OrganicETV
	})
	if capN > 0 && len(comps) > capN {
		comps = comps[:capN]
	}
	for i := range comps {
		comps[i].ListRank = i + 1
	}
	out.Competitors = comps
	return out
}

func snapshotRow(s Snapshot) RankRow {
	return RankRow{
		Domain:       s.Domain,
		OrganicETV:   s.Organic.ETV,
		OrganicCount: s.Organic.Count,
		PaidETV:      s.Organic.PaidETV,
		PaidCount:    s.Organic.PaidCount,
		TrafficCost:  s.Organic.TrafficCost,
		IsNew:        s.Organic.IsNew,
		IsUp:         s.Organic.IsUp,
		IsDown:       s.Organic.IsDown,
		IsLost:       s.Organic.IsLost,
		OrganicOK:    s.OrganicOK,
		Cached:       s.Cached,
	}
}
