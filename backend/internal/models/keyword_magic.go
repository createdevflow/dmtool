package models

import "time"

// KeywordMagicRequest is one billed Keyword Magic Tool Search for a user.
type KeywordMagicRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Keyword   string    `gorm:"not null;size:255" json:"keyword"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (KeywordMagicRequest) TableName() string { return "keyword_magic_requests" }

// VendorKeywordMagicSnapshot caches DataForSEO Labs keyword_suggestions
// plus related_keywords for one seed (Google US/en).
type VendorKeywordMagicSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_keyword_magic" json:"keyword"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_keyword_magic" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_keyword_magic" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorKeywordMagicSnapshot) TableName() string { return "vendor_keyword_magic_snapshots" }
