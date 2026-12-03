package models

import "time"

// ContentToolkitRequest is one billed Content Toolkit Search or LLM draft.
type ContentToolkitRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Kind      string    `gorm:"not null;size:32;index" json:"kind"`
	Seed      string    `gorm:"not null;size:255" json:"seed"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (ContentToolkitRequest) TableName() string { return "content_toolkit_requests" }

// VendorContentToolkitSnapshot caches DataForSEO related keywords + SERP titles.
type VendorContentToolkitSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Kind         string    `gorm:"not null;size:32;uniqueIndex:idx_vendor_content_toolkit" json:"kind"`
	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_content_toolkit" json:"keyword"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_content_toolkit" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_content_toolkit" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorContentToolkitSnapshot) TableName() string { return "vendor_content_toolkit_snapshots" }

// ContentToolkitDraft is one My Content item (article, brief, optimizer, repurpose).
type ContentToolkitDraft struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProjectID uint      `gorm:"not null;index" json:"project_id"`
	Kind      string    `gorm:"not null;size:32;index" json:"kind"`
	Title     string    `gorm:"size:512" json:"title"`
	Body      string    `gorm:"type:text" json:"body"`
	Keyword   string    `gorm:"size:255" json:"keyword"`
	Format    string    `gorm:"size:32" json:"format"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ContentToolkitDraft) TableName() string { return "content_toolkit_drafts" }
