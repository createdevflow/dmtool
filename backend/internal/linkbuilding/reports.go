package linkbuilding

import (
	"strings"

	"backend/internal/models"
	"backend/internal/services"
)

// Cell is an honest metric cell. Empty stays —. Invented scores use not_implemented.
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

func locked(hint string) Cell {
	return Cell{Status: "locked", Label: "Upgrade", Hint: hint}
}

func emptyCell() Cell { return Cell{Status: "empty"} }

func numCell(ok bool, n int) Cell {
	if !ok {
		return emptyCell()
	}
	v := float64(n)
	return Cell{Status: "ok", Value: &v}
}

func textCell(ok bool, s string) Cell {
	if !ok || strings.TrimSpace(s) == "" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

// AnalyticsReports is the Backlink Analytics payload.
type AnalyticsReports struct {
	Overview     AnalyticsOverview             `json:"overview"`
	Referring    []services.ReferringDomain    `json:"referring"`
	Backlinks    []services.BacklinkRow        `json:"backlinks"`
	Anchors      []services.BacklinkAnchor     `json:"anchors"`
	IndexedPages []services.BacklinkPage       `json:"indexed_pages"`
	Competitors  []services.BacklinkCompetitor `json:"competitors"`
	NewLost      []services.NewLostPoint       `json:"new_lost"`
	Networks     []services.ReferringNetwork   `json:"networks"`
	Compare      []services.BulkBacklinkRow    `json:"compare"`
	Bulk         []services.BulkBacklinkRow    `json:"bulk"`
	LinkTypes    map[string]int                `json:"link_types"`
	LinkAttrs    map[string]int                `json:"link_attributes"`
	NetworkGraph Cell                          `json:"network_graph"`
	Outbound     Cell                          `json:"outbound"`
	Authority    Cell                          `json:"authority_score"`
	Visits       Cell                          `json:"monthly_visits"`
	Organic      Cell                          `json:"organic_traffic"`
	Toxicity     Cell                          `json:"toxicity_score"`
	MozDA        Cell                          `json:"moz_da"`
	Honesty      string                        `json:"honesty"`
}

// AnalyticsOverview is the metric strip.
type AnalyticsOverview struct {
	Backlinks        Cell `json:"backlinks"`
	ReferringDomains Cell `json:"referring_domains"`
	ReferringMain    Cell `json:"referring_main_domains"`
	Rank             Cell `json:"rank"`
	SpamScore        Cell `json:"spam_score"`
	BrokenBacklinks  Cell `json:"broken_backlinks"`
	BrokenPages      Cell `json:"broken_pages"`
	ReferringIPs     Cell `json:"referring_ips"`
	ReferringSubnets Cell `json:"referring_subnets"`
	FirstSeen        Cell `json:"first_seen"`
	OutboundDomains  Cell `json:"outbound_domains"`
}

func AnalyticsHonesty(_ AnalyticsLimits) string {
	return "Backlink Analytics uses the DataForSEO Backlinks index (United States language en). Rank is DataForSEO Rank, not Moz Domain Authority and not Semrush Authority Score. Monthly visits, organic traffic, Toxicity Score, Network Graph hops, and Outbound Domains stay Not implemented. Empty cells stay —."
}

func emptyAnalyticsReports(limits AnalyticsLimits) AnalyticsReports {
	return AnalyticsReports{
		Overview: AnalyticsOverview{
			Backlinks: emptyCell(), ReferringDomains: emptyCell(), ReferringMain: emptyCell(),
			Rank: emptyCell(), SpamScore: emptyCell(), BrokenBacklinks: emptyCell(),
			BrokenPages: emptyCell(), ReferringIPs: emptyCell(), ReferringSubnets: emptyCell(),
			FirstSeen: emptyCell(), OutboundDomains: notImplemented("Outbound domains need a separate vendor pull we do not run."),
		},
		Referring:    []services.ReferringDomain{},
		Backlinks:    []services.BacklinkRow{},
		Anchors:      []services.BacklinkAnchor{},
		IndexedPages: []services.BacklinkPage{},
		Competitors:  []services.BacklinkCompetitor{},
		NewLost:      []services.NewLostPoint{},
		Networks:     []services.ReferringNetwork{},
		Compare:      []services.BulkBacklinkRow{},
		Bulk:         []services.BulkBacklinkRow{},
		LinkTypes:    map[string]int{},
		LinkAttrs:    map[string]int{},
		NetworkGraph: notImplemented("Network Graph hops are Semrush-only."),
		Outbound:     notImplemented("Outbound domains are not in this DataForSEO pull."),
		Authority:    notImplemented("Authority Score is Semrush proprietary."),
		Visits:       notImplemented("Monthly visits come from Traffic & Market, which we do not ship."),
		Organic:      notImplemented("Organic traffic on this strip is Organic Rankings, not this lookup."),
		Toxicity:     notImplemented("Toxicity Score is Semrush proprietary. DataForSEO spam_score is shown separately."),
		MozDA:        notImplemented("Moz Domain Authority is not provided."),
		Honesty:      AnalyticsHonesty(limits),
	}
}

// BuildAnalyticsReports maps a vendor snapshot into honest report cells.
func BuildAnalyticsReports(limits AnalyticsLimits, v services.BacklinkAnalyticsResult, hasData bool) AnalyticsReports {
	out := emptyAnalyticsReports(limits)
	if !hasData {
		return out
	}
	ok := v.SummaryOK
	out.Overview.Backlinks = numCell(ok, v.Audit.Backlinks)
	out.Overview.ReferringDomains = numCell(ok, v.Audit.ReferringDomains)
	out.Overview.ReferringMain = numCell(ok, v.Audit.ReferringMainDomains)
	out.Overview.Rank = numCell(ok, v.Audit.Rank)
	out.Overview.SpamScore = numCell(ok, v.Audit.SpamScore)
	out.Overview.BrokenBacklinks = numCell(ok, v.Audit.BrokenBacklinks)
	out.Overview.BrokenPages = numCell(ok, v.Audit.BrokenPages)
	out.Overview.ReferringIPs = numCell(ok, v.Audit.ReferringIPs)
	out.Overview.ReferringSubnets = numCell(ok, v.Audit.ReferringSubnets)
	out.Overview.FirstSeen = textCell(ok, v.Audit.FirstSeen)
	if v.Audit.LinkTypes != nil {
		out.LinkTypes = v.Audit.LinkTypes
	}
	if v.Audit.LinkAttributes != nil {
		out.LinkAttrs = v.Audit.LinkAttributes
	}
	if v.ReferringOK {
		out.Referring = v.Referring
	}
	if v.LinksOK {
		out.Backlinks = v.Links
	}
	if v.AnchorsOK {
		out.Anchors = v.Anchors
	}
	if v.PagesOK {
		out.IndexedPages = v.Pages
	}
	if v.CompetitorsOK {
		out.Competitors = v.Competitors
	}
	if v.NewLostOK {
		out.NewLost = v.NewLost
	}
	if v.NetworksOK {
		out.Networks = v.Networks
	}
	if len(v.Compare) > 0 {
		out.Compare = v.Compare
	}
	if len(v.Bulk) > 0 {
		out.Bulk = v.Bulk
	}
	return out
}

// ReferringReports is the Referring Domains page payload.
type ReferringReports struct {
	Total     Cell                       `json:"total"`
	Referring []services.ReferringDomain `json:"referring"`
	NewLost   []services.NewLostPoint    `json:"new_lost"`
	Honesty   string                     `json:"honesty"`
}

func ReferringHonesty(_ ReferringLimits) string {
	return "Referring domains come from DataForSEO Backlinks referring_domains. Rank is DataForSEO Rank, not Semrush Authority Score. New/Lost chart uses timeseries_new_lost_summary when that section succeeds. Empty cells stay —."
}

func BuildReferringReports(limits ReferringLimits, v services.BacklinkAnalyticsResult, hasData bool) ReferringReports {
	out := ReferringReports{
		Total:     emptyCell(),
		Referring: []services.ReferringDomain{},
		NewLost:   []services.NewLostPoint{},
		Honesty:   ReferringHonesty(limits),
	}
	if !hasData {
		return out
	}
	if v.ReferringOK {
		out.Referring = v.Referring
		out.Total = numCell(true, v.ReferringTotal)
	} else if v.SummaryOK {
		out.Total = numCell(true, v.Audit.ReferringDomains)
	}
	if v.NewLostOK {
		out.NewLost = v.NewLost
	}
	return out
}

// AuditReports is the Backlink Audit page payload.
type AuditReports struct {
	Overview     AnalyticsOverview             `json:"overview"`
	Referring    []services.ReferringDomain    `json:"referring"`
	Backlinks    []services.BacklinkRow        `json:"backlinks"`
	IndexedPages []services.BacklinkPage       `json:"indexed_pages"`
	NewLost      []services.NewLostPoint       `json:"new_lost"`
	LinkTypes    map[string]int                `json:"link_types"`
	LinkAttrs    map[string]int                `json:"link_attributes"`
	Toxicity     Cell                          `json:"toxicity_score"`
	Authority    Cell                          `json:"authority_score"`
	Visits       Cell                          `json:"monthly_visits"`
	GSC          Cell                          `json:"gsc"`
	GA           Cell                          `json:"ga"`
	Majestic     Cell                          `json:"majestic"`
	Email        Cell                          `json:"email"`
	TargetPages  Cell                          `json:"target_pages_lock"`
	LostFound    Cell                          `json:"lost_found_lock"`
	Items        []models.BacklinkAuditItem    `json:"items"`
	Campaign     *models.BacklinkAuditCampaign `json:"campaign,omitempty"`
	Honesty      string                        `json:"honesty"`
}

func AuditHonesty(_ AuditLimits) string {
	return "Backlink Audit lists DataForSEO referring domains and backlinks with vendor spam_score. Toxicity Score, Authority Score, GSC/GA/Majestic merge, and removal email stay Not implemented. Whitelist, Remove, and Disavow lists are local to this account and are not sent to Google. Empty cells stay —."
}

func BuildAuditReports(limits AuditLimits, v services.BacklinkAnalyticsResult, campaign *models.BacklinkAuditCampaign, items []models.BacklinkAuditItem, hasData bool) AuditReports {
	if items == nil {
		items = []models.BacklinkAuditItem{}
	}
	out := AuditReports{
		Overview: AnalyticsOverview{
			Backlinks: emptyCell(), ReferringDomains: emptyCell(), ReferringMain: emptyCell(),
			Rank: emptyCell(), SpamScore: emptyCell(), BrokenBacklinks: emptyCell(),
			BrokenPages: emptyCell(), ReferringIPs: emptyCell(), ReferringSubnets: emptyCell(),
			FirstSeen: emptyCell(), OutboundDomains: notImplemented("Outbound domains are not in this pull."),
		},
		Referring:    []services.ReferringDomain{},
		Backlinks:    []services.BacklinkRow{},
		IndexedPages: []services.BacklinkPage{},
		NewLost:      []services.NewLostPoint{},
		LinkTypes:    map[string]int{},
		LinkAttrs:    map[string]int{},
		Toxicity:     notImplemented("Toxicity Score is Semrush proprietary. Hover spam_score from DataForSEO instead."),
		Authority:    notImplemented("Authority Score is Semrush proprietary."),
		Visits:       notImplemented("Monthly visits need Traffic & Market."),
		GSC:          notImplemented("Google Search Console merge is not wired into this audit."),
		GA:           notImplemented("Google Analytics referral traffic is not wired into this audit."),
		Majestic:     notImplemented("Majestic import is not implemented."),
		Email:        notImplemented("Removal email (Gmail/Outlook) is not implemented."),
		TargetPages:  Cell{Status: "ok"},
		LostFound:    Cell{Status: "ok"},
		Items:        items,
		Campaign:     campaign,
		Honesty:      AuditHonesty(limits),
	}
	if !limits.TargetPages {
		out.TargetPages = locked("Target Pages is paid-only, matching Semrush.")
	}
	if !limits.LostFound {
		out.LostFound = locked("Lost & Found is paid-only, matching Semrush.")
	}
	if !hasData {
		return out
	}
	ok := v.SummaryOK
	out.Overview.Backlinks = numCell(ok, v.Audit.Backlinks)
	out.Overview.ReferringDomains = numCell(ok, v.Audit.ReferringDomains)
	out.Overview.ReferringMain = numCell(ok, v.Audit.ReferringMainDomains)
	out.Overview.Rank = numCell(ok, v.Audit.Rank)
	out.Overview.SpamScore = numCell(ok, v.Audit.SpamScore)
	out.Overview.BrokenBacklinks = numCell(ok, v.Audit.BrokenBacklinks)
	out.Overview.BrokenPages = numCell(ok, v.Audit.BrokenPages)
	out.Overview.ReferringIPs = numCell(ok, v.Audit.ReferringIPs)
	out.Overview.ReferringSubnets = numCell(ok, v.Audit.ReferringSubnets)
	out.Overview.FirstSeen = textCell(ok, v.Audit.FirstSeen)
	if v.Audit.LinkTypes != nil {
		out.LinkTypes = v.Audit.LinkTypes
	}
	if v.Audit.LinkAttributes != nil {
		out.LinkAttrs = v.Audit.LinkAttributes
	}
	if v.ReferringOK {
		out.Referring = v.Referring
	}
	if v.LinksOK {
		out.Backlinks = v.Links
	}
	if limits.TargetPages && v.PagesOK {
		out.IndexedPages = v.Pages
	}
	if limits.LostFound && v.NewLostOK {
		out.NewLost = v.NewLost
	}
	return out
}
