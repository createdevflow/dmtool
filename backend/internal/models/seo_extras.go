package models

import "time"

// PageInspectRequest is one billed in-app page inspect (SEOquake analog).
type PageInspectRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	URL       string    `gorm:"not null;size:1024" json:"url"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (PageInspectRequest) TableName() string { return "page_inspect_requests" }

// VendorPageInspectSnapshot caches crawler HTML inspect output. Shared across users.
type VendorPageInspectSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	URL       string    `gorm:"not null;size:1024;uniqueIndex:idx_vendor_page_inspect" json:"url"`
	Source    string    `gorm:"not null;size:32" json:"source"`
	Payload   string    `gorm:"type:text" json:"-"`
	FetchedAt time.Time `json:"fetched_at"`
}

func (VendorPageInspectSnapshot) TableName() string { return "vendor_page_inspect_snapshots" }

// DomainRankRequest is one billed Domain Rank (Semrush Rank analog) search.
type DomainRankRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (DomainRankRequest) TableName() string { return "domain_rank_requests" }
