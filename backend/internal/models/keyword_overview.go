package models

import "time"

// KeywordOverviewRequest is one billed Keyword Overview Search for a user.
type KeywordOverviewRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Keyword   string    `gorm:"not null;size:255" json:"keyword"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (KeywordOverviewRequest) TableName() string { return "keyword_overview_requests" }

// VendorKeywordOverviewSnapshot caches DataForSEO Labs keyword_overview
// for one keyword (Google US/en). Shared across users — public Labs data.
type VendorKeywordOverviewSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_keyword_overview" json:"keyword"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_keyword_overview" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_keyword_overview" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorKeywordOverviewSnapshot) TableName() string { return "vendor_keyword_overview_snapshots" }
