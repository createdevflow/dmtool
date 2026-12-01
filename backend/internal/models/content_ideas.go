package models

import "time"

// TopicResearchRequest is one billed Topic Research search for a user.
type TopicResearchRequest struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	Keyword    string    `gorm:"not null;size:255" json:"keyword"`
	Competitor string    `gorm:"size:255" json:"competitor"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

func (TopicResearchRequest) TableName() string { return "topic_research_requests" }

// VendorTopicResearchSnapshot caches Labs + SERP headlines for one seed.
type VendorTopicResearchSnapshot struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_topic_research" json:"keyword"`
	Competitor   string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_topic_research" json:"competitor"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_topic_research" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_topic_research" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorTopicResearchSnapshot) TableName() string { return "vendor_topic_research_snapshots" }

// ContentTemplateRequest is one billed SEO Content Template generation.
// Units is the number of keywords analyzed (SEO Ideas units).
type ContentTemplateRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Keywords  string    `gorm:"not null;size:1024" json:"keywords"`
	Units     int       `gorm:"not null;default:1" json:"units"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (ContentTemplateRequest) TableName() string { return "content_template_requests" }

// VendorContentTemplateSnapshot caches SERP rivals + Labs related keywords.
type VendorContentTemplateSnapshot struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	KeywordKey   string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_content_template" json:"keyword_key"`
	Device       string    `gorm:"not null;size:16;uniqueIndex:idx_vendor_content_template" json:"device"`
	LocationCode int       `gorm:"not null;uniqueIndex:idx_vendor_content_template" json:"location_code"`
	LanguageCode string    `gorm:"not null;size:8;uniqueIndex:idx_vendor_content_template" json:"language_code"`
	Source       string    `gorm:"not null;size:32" json:"source"`
	Payload      string    `gorm:"type:text" json:"-"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func (VendorContentTemplateSnapshot) TableName() string { return "vendor_content_template_snapshots" }

// SEOContentTemplate is a saved brief the writing assistant can load.
type SEOContentTemplate struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProjectID uint      `gorm:"not null;index" json:"project_id"`
	Keywords  string    `gorm:"not null;size:1024" json:"keywords"`
	Device    string    `gorm:"not null;size:16" json:"device"`
	Payload   string    `gorm:"type:text" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (SEOContentTemplate) TableName() string { return "seo_content_templates" }

// SWADocument is one SEO Writing Assistant document.
type SWADocument struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	ProjectID  uint      `gorm:"not null;index" json:"project_id"`
	Title      string    `gorm:"size:512" json:"title"`
	Body       string    `gorm:"type:text" json:"body"`
	Keywords   string    `gorm:"size:1024" json:"keywords"`
	TemplateID uint      `json:"template_id"`
	Device     string    `gorm:"size:16" json:"device"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (SWADocument) TableName() string { return "swa_documents" }

// SWAWordUse records Smart Writer Words consumed by AI actions.
type SWAWordUse struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Words     int       `gorm:"not null;default:0" json:"words"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (SWAWordUse) TableName() string { return "swa_word_uses" }
