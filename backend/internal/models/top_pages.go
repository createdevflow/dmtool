package models

import "time"

// TopPagesRequest is one billed Top Pages / Organic Rankings Pages Search.
type TopPagesRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (TopPagesRequest) TableName() string { return "top_pages_requests" }

// VendorTopPagesSnapshot caches DataForSEO Labs relevant_pages for one domain
// (Google US/en).
type VendorTopPagesSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Domain       string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_top_pages" json:"domain"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_top_pages" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_top_pages" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorTopPagesSnapshot) TableName() string { return "vendor_top_pages_snapshots" }
