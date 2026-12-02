package models

import "time"

// BacklinkAnalyticsRequest is one billed Backlink Analytics Search.
type BacklinkAnalyticsRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (BacklinkAnalyticsRequest) TableName() string { return "backlink_analytics_requests" }

// ReferringDomainsRequest is one billed Referring Domains Search.
type ReferringDomainsRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (ReferringDomainsRequest) TableName() string { return "referring_domains_requests" }

// BacklinkAuditRequest is one billed Backlink Audit re-run.
type BacklinkAuditRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProjectID uint      `gorm:"not null;index" json:"project_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (BacklinkAuditRequest) TableName() string { return "backlink_audit_requests" }

// VendorBacklinkAnalyticsSnapshot caches a DataForSEO backlink analytics payload.
// Shared across users — public index data, not GSC.
type VendorBacklinkAnalyticsSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Domain       string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_backlink_analytics" json:"domain"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_backlink_analytics" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_backlink_analytics" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorBacklinkAnalyticsSnapshot) TableName() string {
	return "vendor_backlink_analytics_snapshots"
}

// BacklinkAuditCampaign is per-project audit setup (scope, brand, categories, countries).
type BacklinkAuditCampaign struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	ProjectID  uint      `gorm:"not null;uniqueIndex:idx_backlink_audit_campaign" json:"project_id"`
	Domain     string    `gorm:"not null;size:255;uniqueIndex:idx_backlink_audit_campaign" json:"domain"`
	Scope      string    `gorm:"not null;size:32" json:"scope"`
	BrandName  string    `gorm:"size:255" json:"brand_name"`
	Categories string    `gorm:"type:text" json:"categories"`
	Countries  string    `gorm:"type:text" json:"countries"`
}

func (BacklinkAuditCampaign) TableName() string { return "backlink_audit_campaigns" }

// BacklinkAuditItem is a local whitelist / remove / disavow row. It is not
// sent to Google or emailed to webmasters.
type BacklinkAuditItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProjectID uint      `gorm:"not null;index" json:"project_id"`
	Domain    string    `gorm:"not null;size:255;index" json:"domain"`
	Kind      string    `gorm:"not null;size:16;index" json:"kind"`
	Scope     string    `gorm:"not null;size:16" json:"scope"`
	Target    string    `gorm:"not null;size:512" json:"target"`
	SourceURL string    `gorm:"size:1024" json:"source_url"`
	Anchor    string    `gorm:"size:512" json:"anchor"`
}

func (BacklinkAuditItem) TableName() string { return "backlink_audit_items" }
