package socialtoolkit

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"backend/internal/models"
)

// Cell is an honest metric cell. Empty stays —. Invented Semrush scores use not_implemented.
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
	return Cell{Status: "locked", Label: "Locked", Hint: hint}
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

func int64Cell(ok bool, n int64) Cell { return numCell(ok, float64(n)) }

func textCell(ok bool, s string) Cell {
	if !ok || strings.TrimSpace(s) == "" {
		return emptyCell()
	}
	return Cell{Status: "ok", Text: s}
}

// PublishPlatforms we can actually schedule through the calendar publisher.
var PublishPlatforms = []string{"instagram", "facebook", "linkedin"}

// UnsupportedPublishPlatforms exist in Semrush Poster and stay Not implemented here.
var UnsupportedPublishPlatforms = []string{"tiktok", "pinterest", "gbp", "youtube"}

func IsPublishPlatform(platform string) bool {
	p := strings.ToLower(strings.TrimSpace(platform))
	for _, allowed := range PublishPlatforms {
		if p == allowed {
			return true
		}
	}
	return false
}

func NormalizeHandle(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "@")
	s = strings.TrimPrefix(s, "https://instagram.com/")
	s = strings.TrimPrefix(s, "https://www.instagram.com/")
	s = strings.TrimPrefix(s, "http://instagram.com/")
	s = strings.TrimPrefix(s, "http://www.instagram.com/")
	s = strings.Split(s, "?")[0]
	s = strings.Trim(s, "/")
	return strings.ToLower(strings.TrimSpace(s))
}

func NormalizePlatform(raw string) string {
	p := strings.ToLower(strings.TrimSpace(raw))
	switch p {
	case "ig", "insta", "instagram":
		return "instagram"
	case "fb", "facebook":
		return "facebook"
	case "li", "linkedin":
		return "linkedin"
	case "yt", "youtube":
		return "youtube"
	case "pin", "pinterest":
		return "pinterest"
	case "tt", "tiktok":
		return "tiktok"
	case "gbp", "google", "google business", "google business profile":
		return "gbp"
	case "twitch":
		return "twitch"
	default:
		return p
	}
}

// LiveMetrics drops simulated rows. Honesty sprint: never show hash estimates.
func LiveMetrics(in []models.SocialMetric) []models.SocialMetric {
	out := make([]models.SocialMetric, 0, len(in))
	for _, m := range in {
		if m.IsSimulated {
			continue
		}
		out = append(out, m)
	}
	return out
}

type PlatformCard struct {
	Platform        string `json:"platform"`
	Handle          string `json:"handle,omitempty"`
	Connected       bool   `json:"connected"`
	Source          string `json:"source,omitempty"`
	Followers       Cell   `json:"followers"`
	Following       Cell   `json:"following"`
	Posts           Cell   `json:"posts"`
	Reach           Cell   `json:"reach"`
	Engagement      Cell   `json:"engagement"`
	EngagementCount Cell   `json:"engagement_count"`
	DisplayName     Cell   `json:"display_name"`
}

type HistoryPoint struct {
	RecordedAt string  `json:"recorded_at"`
	Platform   string  `json:"platform"`
	Followers  float64 `json:"followers"`
	Reach      float64 `json:"reach"`
}

// DashboardReports is the Social Dashboard analog.
type DashboardReports struct {
	Audience           Cell           `json:"audience"`
	Engagement         Cell           `json:"engagement"`
	Impressions        Cell           `json:"impressions"`
	PostingFrequency   Cell           `json:"posting_frequency"`
	AIPostingTips      Cell           `json:"ai_posting_tips"`
	BestTime           Cell           `json:"best_time"`
	Platforms          []PlatformCard `json:"platforms"`
	History            []HistoryPoint `json:"history"`
	ScheduledThisMonth Cell           `json:"scheduled_this_month"`
	Honesty            string         `json:"honesty"`
}

func DashboardHonesty() string {
	return "Social Dashboard uses this project's live connected-account snapshots (Meta or LinkedIn) plus scheduled calendar posts. Simulated rows are hidden. Impressions stay — unless reach was stored. AI posting-frequency tips stay Not implemented. Empty cells stay —."
}

func EmptyDashboard() DashboardReports {
	return DashboardReports{
		Audience:           emptyCell(),
		Engagement:         emptyCell(),
		Impressions:        emptyCell(),
		PostingFrequency:   emptyCell(),
		AIPostingTips:      notImplemented("Semrush AI posting-frequency tips need their model. We do not invent a cadence."),
		BestTime:           emptyCell(),
		Platforms:          []PlatformCard{},
		History:            []HistoryPoint{},
		ScheduledThisMonth: emptyCell(),
		Honesty:            DashboardHonesty(),
	}
}

type AccountRef struct {
	Platform  string
	Handle    string
	Connected bool
	Source    string
}

func BuildDashboard(live []models.SocialMetric, history []models.SocialMetric, accounts []AccountRef, scheduledThisMonth int, limits Limits) DashboardReports {
	out := EmptyDashboard()
	if limits.ScheduledPostsMonth < 0 {
		out.ScheduledThisMonth = intCell(true, scheduledThisMonth)
	} else {
		out.ScheduledThisMonth = intCell(true, scheduledThisMonth)
	}

	byPlat := map[string]models.SocialMetric{}
	for _, m := range live {
		p := NormalizePlatform(m.Platform)
		if p == "" {
			continue
		}
		if _, ok := byPlat[p]; !ok {
			byPlat[p] = m
		}
	}

	seen := map[string]bool{}
	cards := []PlatformCard{}
	var audience int64
	var engSum float64
	engN := 0
	var reach int64
	hasAudience, hasReach := false, false

	addCard := func(ref AccountRef) {
		p := NormalizePlatform(ref.Platform)
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		card := PlatformCard{Platform: p, Handle: ref.Handle, Connected: ref.Connected, Source: ref.Source}
		if m, ok := byPlat[p]; ok {
			if ref.Handle == "" {
				card.Handle = strings.TrimSpace(m.DisplayName)
			}
			card.Followers = int64Cell(m.Followers > 0, m.Followers)
			card.Following = int64Cell(m.FollowingCount > 0, m.FollowingCount)
			card.Posts = int64Cell(m.PostsCount > 0, m.PostsCount)
			card.Reach = int64Cell(m.Reach > 0, m.Reach)
			card.Engagement = numCell(m.Engagement > 0, m.Engagement)
			card.EngagementCount = int64Cell(m.EngagementCount > 0, m.EngagementCount)
			card.DisplayName = textCell(true, m.DisplayName)
			if m.Followers > 0 {
				audience += m.Followers
				hasAudience = true
			}
			if m.Engagement > 0 {
				engSum += m.Engagement
				engN++
			}
			if m.Reach > 0 {
				reach += m.Reach
				hasReach = true
			}
		} else {
			card.Followers = emptyCell()
			card.Following = emptyCell()
			card.Posts = emptyCell()
			card.Reach = emptyCell()
			card.Engagement = emptyCell()
			card.EngagementCount = emptyCell()
			card.DisplayName = emptyCell()
		}
		cards = append(cards, card)
	}

	for _, ref := range accounts {
		addCard(ref)
	}
	for p, m := range byPlat {
		addCard(AccountRef{Platform: p, Handle: m.DisplayName, Source: "metric"})
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Platform < cards[j].Platform })
	out.Platforms = cards
	out.Audience = int64Cell(hasAudience, audience)
	if engN > 0 {
		out.Engagement = numCell(true, engSum/float64(engN))
	}
	out.Impressions = int64Cell(hasReach, reach)

	best := bestPostingDay(live)
	out.BestTime = textCell(best != "", best)

	hist := []HistoryPoint{}
	for _, m := range history {
		if m.IsSimulated || m.RecordedAt.IsZero() {
			continue
		}
		hist = append(hist, HistoryPoint{
			RecordedAt: m.RecordedAt.UTC().Format(time.RFC3339),
			Platform:   NormalizePlatform(m.Platform),
			Followers:  float64(m.Followers),
			Reach:      float64(m.Reach),
		})
	}
	if len(hist) > limits.ResultsPerReport {
		hist = hist[:limits.ResultsPerReport]
	}
	out.History = hist
	return out
}

func bestPostingDay(live []models.SocialMetric) string {
	type dayN struct {
		Day    string `json:"day"`
		Active int    `json:"active"`
	}
	best, n := "", 0
	for _, m := range live {
		if strings.TrimSpace(m.ActiveTimes) == "" {
			continue
		}
		var days []dayN
		if err := json.Unmarshal([]byte(m.ActiveTimes), &days); err == nil {
			for _, d := range days {
				if d.Active > n && d.Day != "" {
					n = d.Active
					best = d.Day
				}
			}
			continue
		}
		var obj map[string]float64
		if err := json.Unmarshal([]byte(m.ActiveTimes), &obj); err == nil {
			for k, v := range obj {
				if int(v) > n && k != "" {
					n = int(v)
					best = k
				}
			}
		}
	}
	return best
}

type PosterPost struct {
	ID             uint   `json:"id"`
	Title          string `json:"title"`
	Platform       string `json:"platform"`
	ContentType    string `json:"content_type"`
	Caption        string `json:"caption"`
	Tags           string `json:"tags"`
	PublishStatus  string `json:"publish_status"`
	PipelineStatus string `json:"pipeline_status"`
	DueDate        string `json:"due_date,omitempty"`
	PublishedAt    string `json:"published_at,omitempty"`
	PublishError   string `json:"publish_error,omitempty"`
	AssetURL       string `json:"asset_url,omitempty"`
}

type PosterReports struct {
	ChromeExtension Cell         `json:"chrome_extension"`
	CSVImport       Cell         `json:"csv_import"`
	RSSIdeas        Cell         `json:"rss_ideas"`
	TikTok          Cell         `json:"tiktok"`
	Pinterest       Cell         `json:"pinterest"`
	GBP             Cell         `json:"gbp"`
	YouTube         Cell         `json:"youtube"`
	BestTimeAI      Cell         `json:"best_time_ai"`
	Supported       []string     `json:"supported_platforms"`
	Posts           []PosterPost `json:"posts"`
	ScheduledUsed   int          `json:"scheduled_used"`
	Honesty         string       `json:"honesty"`
}

func PosterHonesty() string {
	return "Social Poster schedules Instagram, Facebook, and LinkedIn through this project's calendar. The worker publishes when a due date arrives if Meta or LinkedIn OAuth is connected. TikTok, Pinterest, Google Business Profile, YouTube, CSV import, RSS, and the Chrome extension stay Not implemented. Empty cells stay —."
}

func BuildPoster(tasks []models.Task, scheduledUsed int, limits Limits) PosterReports {
	posts := make([]PosterPost, 0, len(tasks))
	for _, t := range tasks {
		p := PosterPost{
			ID:             t.ID,
			Title:          t.Title,
			Platform:       NormalizePlatform(t.Platform),
			ContentType:    t.ContentType,
			Caption:        t.Caption,
			Tags:           t.Tags,
			PublishStatus:  t.PublishStatus,
			PipelineStatus: t.PipelineStatus,
			PublishError:   t.PublishError,
			AssetURL:       t.AssetURL,
		}
		if t.DueDate != nil {
			p.DueDate = t.DueDate.UTC().Format(time.RFC3339)
		}
		if t.PublishedAt != nil {
			p.PublishedAt = t.PublishedAt.UTC().Format(time.RFC3339)
		}
		posts = append(posts, p)
		if limits.ResultsPerReport > 0 && len(posts) >= limits.ResultsPerReport {
			break
		}
	}
	return PosterReports{
		ChromeExtension: notImplemented("Semrush Social Poster Chrome extension is not this product."),
		CSVImport:       notImplemented("CSV import of up to 100 posts is Semrush-only."),
		RSSIdeas:        notImplemented("RSS content ideas are Semrush-only."),
		TikTok:          notImplemented("TikTok publishing is not connected."),
		Pinterest:       notImplemented("Pinterest publishing is not connected."),
		GBP:             notImplemented("Google Business Profile publishing is not connected."),
		YouTube:         notImplemented("YouTube publishing is not connected."),
		BestTimeAI:      notImplemented("Semrush best-time-to-post AI is not connected. Best posting day on Dashboard uses stored follower-active times when present."),
		Supported:       append([]string{}, PublishPlatforms...),
		Posts:           posts,
		ScheduledUsed:   scheduledUsed,
		Honesty:         PosterHonesty(),
	}
}

type TrackerRow struct {
	ID         uint   `json:"id"`
	Platform   string `json:"platform"`
	Handle     string `json:"handle"`
	Name       Cell   `json:"name"`
	Followers  Cell   `json:"followers"`
	Following  Cell   `json:"following"`
	Posts      Cell   `json:"posts"`
	Engagement Cell   `json:"engagement"`
	TopPosts   Cell   `json:"top_posts"`
	Hashtags   Cell   `json:"hashtags"`
	History    Cell   `json:"history"`
	Source     string `json:"source,omitempty"`
	Cached     bool   `json:"cached"`
	OK         bool   `json:"ok"`
}

type TrackerSnapshot struct {
	Platform   string    `json:"platform"`
	Handle     string    `json:"handle"`
	Name       string    `json:"name,omitempty"`
	Bio        string    `json:"bio,omitempty"`
	Followers  int64     `json:"followers"`
	Following  int64     `json:"following"`
	Posts      int64     `json:"posts"`
	ProfilePic string    `json:"profile_pic,omitempty"`
	Source     string    `json:"source"`
	FetchedAt  time.Time `json:"fetched_at"`
}

type TrackerReports struct {
	Facebook  Cell         `json:"facebook"`
	YouTube   Cell         `json:"youtube"`
	Pinterest Cell         `json:"pinterest"`
	TikTok    Cell         `json:"tiktok"`
	TopPosts  Cell         `json:"top_posts"`
	Hashtags  Cell         `json:"hashtags"`
	History   Cell         `json:"history"`
	Rows      []TrackerRow `json:"rows"`
	Honesty   string       `json:"honesty"`
}

func TrackerHonesty() string {
	return "Social Tracker lists competitor Instagram handles you add. Live figures come from Meta Business Discovery when Instagram is connected, or from a public Instagram lookup. Simulated estimates are discarded. Facebook, YouTube, Pinterest, TikTok, top posts, hashtags, and 60-day history stay Not implemented. Empty cells stay —."
}

func EmptyTracker() TrackerReports {
	return TrackerReports{
		Facebook:  notImplemented("Facebook competitor tracking needs a public-page vendor we do not have without Page OAuth on that page."),
		YouTube:   notImplemented("YouTube competitor tracking is not connected."),
		Pinterest: notImplemented("Pinterest competitor tracking is not connected."),
		TikTok:    notImplemented("TikTok competitor tracking is not connected."),
		TopPosts:  notImplemented("Competitor top posts are Semrush-only in this replica."),
		Hashtags:  notImplemented("Competitor hashtag reports are Semrush-only."),
		History:   notImplemented("Semrush keeps ~60 days of competitor history. We store the latest 24h snapshot only."),
		Rows:      []TrackerRow{},
		Honesty:   TrackerHonesty(),
	}
}

func BuildTrackerRow(id uint, platform, handle string, snap *TrackerSnapshot, cached bool) TrackerRow {
	row := TrackerRow{
		ID:         id,
		Platform:   NormalizePlatform(platform),
		Handle:     NormalizeHandle(handle),
		Name:       emptyCell(),
		Followers:  emptyCell(),
		Following:  emptyCell(),
		Posts:      emptyCell(),
		Engagement: emptyCell(),
		TopPosts:   notImplemented("Competitor top posts are not stored."),
		Hashtags:   notImplemented("Competitor hashtags are not stored."),
		History:    notImplemented("Only the latest snapshot is stored."),
	}
	if row.Platform != "instagram" {
		row.Followers = notImplemented("Only Instagram competitor lookups are connected.")
		return row
	}
	if snap == nil {
		return row
	}
	row.Name = textCell(true, snap.Name)
	row.Followers = int64Cell(snap.Followers > 0, snap.Followers)
	row.Following = int64Cell(snap.Following > 0, snap.Following)
	row.Posts = int64Cell(snap.Posts > 0, snap.Posts)
	row.Source = snap.Source
	row.Cached = cached
	row.OK = snap.Followers > 0 || snap.Name != ""
	return row
}

type ContentPost struct {
	Platform     string `json:"platform"`
	Type         string `json:"type,omitempty"`
	Permalink    string `json:"permalink,omitempty"`
	Caption      string `json:"caption,omitempty"`
	Interactions Cell   `json:"interactions"`
	Tags         Cell   `json:"tags"`
}

type ContentMixRow struct {
	Type  string `json:"type"`
	Count Cell   `json:"count"`
}

type ContentInsightsReports struct {
	Campaigns  Cell            `json:"campaigns"`
	Tags       Cell            `json:"tags"`
	ContentMix []ContentMixRow `json:"content_mix"`
	Posts      []ContentPost   `json:"posts"`
	Published  Cell            `json:"published"`
	Engagement Cell            `json:"engagement"`
	Honesty    string          `json:"honesty"`
}

func ContentInsightsHonesty() string {
	return "Social Content Insights reads top posts and content-mix JSON stored on this project's live social snapshots, plus tags on calendar posts. Campaign reports stay Not implemented until we store campaign IDs. Empty cells stay —."
}

func BuildContentInsights(live []models.SocialMetric, tasks []models.Task, limits Limits) ContentInsightsReports {
	out := ContentInsightsReports{
		Campaigns:  notImplemented("Semrush campaign filters need Poster campaign IDs. We do not invent campaigns."),
		Tags:       emptyCell(),
		ContentMix: []ContentMixRow{},
		Posts:      []ContentPost{},
		Published:  emptyCell(),
		Engagement: emptyCell(),
		Honesty:    ContentInsightsHonesty(),
	}
	tagSeen := map[string]int{}
	var eng int64
	hasEng := false
	posts := []ContentPost{}
	mix := map[string]int{}

	for _, m := range live {
		if m.EngagementCount > 0 {
			eng += m.EngagementCount
			hasEng = true
		}
		if strings.TrimSpace(m.TopContent) != "" {
			var raw []map[string]any
			if err := json.Unmarshal([]byte(m.TopContent), &raw); err == nil {
				for _, p := range raw {
					cp := ContentPost{Platform: NormalizePlatform(m.Platform)}
					if t, _ := p["type"].(string); t != "" {
						cp.Type = t
						mix[strings.ToLower(t)]++
					}
					if u, _ := p["permalink"].(string); u != "" {
						cp.Permalink = u
					}
					if c, _ := p["caption"].(string); c != "" {
						cp.Caption = c
					}
					inter := jsonNumber(p["interactions"])
					if inter == 0 {
						inter = jsonNumber(p["engagement"])
					}
					cp.Interactions = numCell(inter > 0, inter)
					cp.Tags = emptyCell()
					posts = append(posts, cp)
				}
			}
		}
		if strings.TrimSpace(m.ContentSplit) != "" {
			var split []map[string]any
			if err := json.Unmarshal([]byte(m.ContentSplit), &split); err == nil {
				for _, row := range split {
					t, _ := row["type"].(string)
					if t == "" {
						t, _ = row["name"].(string)
					}
					n := jsonNumber(row["count"])
					if t != "" && n > 0 {
						mix[strings.ToLower(t)] += int(n)
					}
				}
			}
		}
	}
	for _, t := range tasks {
		for _, tag := range strings.FieldsFunc(t.Tags, func(r rune) bool {
			return r == ',' || r == ' ' || r == ';'
		}) {
			tag = strings.TrimSpace(strings.ToLower(tag))
			if tag == "" {
				continue
			}
			tagSeen[tag]++
		}
	}
	if len(tagSeen) > 0 {
		keys := make([]string, 0, len(tagSeen))
		for k := range tagSeen {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out.Tags = textCell(true, strings.Join(keys, ", "))
	}
	mixRows := make([]ContentMixRow, 0, len(mix))
	for k, n := range mix {
		mixRows = append(mixRows, ContentMixRow{Type: k, Count: intCell(n > 0, n)})
	}
	sort.Slice(mixRows, func(i, j int) bool { return mixRows[i].Type < mixRows[j].Type })
	out.ContentMix = mixRows
	if limits.ResultsPerReport > 0 && len(posts) > limits.ResultsPerReport {
		posts = posts[:limits.ResultsPerReport]
	}
	out.Posts = posts
	out.Published = intCell(len(posts) > 0, len(posts))
	out.Engagement = int64Cell(hasEng, eng)
	return out
}

func jsonNumber(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	default:
		return 0
	}
}

type AnalyticsReports struct {
	PDFExport     Cell           `json:"pdf_export"`
	EmailReports  Cell           `json:"email_reports"`
	AudienceDemos Cell           `json:"audience_demos"`
	PageViews     Cell           `json:"page_views"`
	Platforms     []PlatformCard `json:"platforms"`
	History       []HistoryPoint `json:"history"`
	Honesty       string         `json:"honesty"`
}

func AnalyticsHonesty() string {
	return "Social Analytics is first-party data from this project's live Meta or LinkedIn snapshots. PDF and email reports stay Not implemented. Audience demographics show only when Meta stored them. Empty cells stay —."
}

func BuildAnalytics(live []models.SocialMetric, history []models.SocialMetric, accounts []AccountRef, limits Limits) AnalyticsReports {
	dash := BuildDashboard(live, history, accounts, 0, limits)
	demos := emptyCell()
	pageViews := emptyCell()
	for _, m := range live {
		if strings.TrimSpace(m.AudienceInsights) != "" && m.AudienceInsights != "{}" && m.AudienceInsights != "null" {
			demos = textCell(true, "Stored on snapshot")
		}
		if m.ProfileVisits > 0 {
			pageViews = int64Cell(true, m.ProfileVisits)
		}
	}
	return AnalyticsReports{
		PDFExport:     notImplemented("PDF social reports are Semrush-only."),
		EmailReports:  notImplemented("Scheduled email social reports are Semrush-only."),
		AudienceDemos: demos,
		PageViews:     pageViews,
		Platforms:     dash.Platforms,
		History:       dash.History,
		Honesty:       AnalyticsHonesty(),
	}
}

type InfluencerReports struct {
	Discovery Cell   `json:"discovery"`
	Campaigns Cell   `json:"campaigns"`
	YouTube   Cell   `json:"youtube"`
	Instagram Cell   `json:"instagram"`
	TikTok    Cell   `json:"tiktok"`
	Twitch    Cell   `json:"twitch"`
	FitScore  Cell   `json:"fit_score"`
	Honesty   string `json:"honesty"`
}

func InfluencerHonesty() string {
	return "Influencer Analytics is a Semrush Social Toolkit Business add-on. We have no influencer graph (YouTube, Instagram, TikTok, Twitch). Discovery, campaigns, and fit scores stay Not implemented. Empty cells stay —."
}

func BuildInfluencer(limits Limits) InfluencerReports {
	hint := "No influencer discovery vendor is connected."
	cell := notImplemented(hint)
	if !limits.InfluencerAccess {
		cell = locked("Influencer Analytics is on the Advanced analog of Semrush Business. Even there, we have no vendor feed.")
	}
	return InfluencerReports{
		Discovery: cell,
		Campaigns: cell,
		YouTube:   notImplemented("YouTube influencer graph is not connected."),
		Instagram: notImplemented("Instagram influencer graph is not connected."),
		TikTok:    notImplemented("TikTok influencer graph is not connected."),
		Twitch:    notImplemented("Twitch influencer graph is not connected."),
		FitScore:  notImplemented("We do not invent an influencer fit score."),
		Honesty:   InfluencerHonesty(),
	}
}

type MediaMonitoringReports struct {
	Mentions  Cell   `json:"mentions"`
	Sentiment Cell   `json:"sentiment"`
	Social    Cell   `json:"social"`
	Reviews   Cell   `json:"reviews"`
	Forums    Cell   `json:"forums"`
	News      Cell   `json:"news"`
	Blogs     Cell   `json:"blogs"`
	Podcasts  Cell   `json:"podcasts"`
	Keywords  Cell   `json:"keywords"`
	Honesty   string `json:"honesty"`
}

func MediaHonesty() string {
	return "Media Monitoring is Semrush social listening (Business plan). We have no mention corpus across social, reviews, forums, news, blogs, or podcasts. Sentiment and volumes stay Not implemented. Empty cells stay —."
}

func BuildMediaMonitoring(limits Limits) MediaMonitoringReports {
	hint := "No listening corpus is connected."
	cell := notImplemented(hint)
	if !limits.MediaMonitoring {
		cell = locked("Media Monitoring is on the Advanced analog of Semrush Business. Even there, we have no listening feed.")
	}
	return MediaMonitoringReports{
		Mentions:  cell,
		Sentiment: notImplemented("Sentiment (positive / neutral / negative) needs a listening vendor."),
		Social:    notImplemented("Social mention firehose is not connected."),
		Reviews:   notImplemented("Review-site listening is not connected."),
		Forums:    notImplemented("Forum listening is not connected."),
		News:      notImplemented("News listening is not connected."),
		Blogs:     notImplemented("Blog listening is not connected."),
		Podcasts:  notImplemented("Podcast listening is not connected."),
		Keywords:  intCell(limits.MediaKeywords > 0 && limits.MediaMonitoring, limits.MediaKeywords),
		Honesty:   MediaHonesty(),
	}
}
