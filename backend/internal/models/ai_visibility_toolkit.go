package models

import "time"

// PromptResearchRequest is one billed Prompt Research Search for a user.
type PromptResearchRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Keyword   string    `gorm:"not null;size:255" json:"keyword"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (PromptResearchRequest) TableName() string { return "prompt_research_requests" }

// VendorPromptResearchSnapshot caches DataForSEO AI keyword volume plus
// LLM Mentions for one seed (United States / English).
type VendorPromptResearchSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_prompt_research" json:"keyword"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_prompt_research" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_prompt_research" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorPromptResearchSnapshot) TableName() string { return "vendor_prompt_research_snapshots" }

// BrandPerformanceRequest is one billed Brand Performance lookup.
type BrandPerformanceRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Domain    string    `gorm:"not null;size:255" json:"domain"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (BrandPerformanceRequest) TableName() string { return "brand_performance_requests" }
