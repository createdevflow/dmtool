package models

import "time"

// SavedKeywordRequest is one billed Saved Keywords Add for a user.
type SavedKeywordRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Keywords  string    `gorm:"not null;size:2048" json:"keywords"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (SavedKeywordRequest) TableName() string { return "saved_keyword_requests" }

// SavedKeywordRefresh is one billed metric-refresh unit batch.
type SavedKeywordRefresh struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Units     int       `gorm:"not null" json:"units"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (SavedKeywordRefresh) TableName() string { return "saved_keyword_refreshes" }

// SavedKeywordList is a stored keyword list for a project.
type SavedKeywordList struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	ProjectID    uint      `gorm:"not null;index" json:"project_id"`
	Name         string    `gorm:"not null;size:255" json:"name"`
	KeywordCount int       `json:"keyword_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SavedKeywordList) TableName() string { return "saved_keyword_lists" }

// SavedKeywordItem is one keyword on a Saved Keywords list.
type SavedKeywordItem struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ListID       uint      `gorm:"not null;uniqueIndex:idx_saved_keyword_item" json:"list_id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	Keyword      string    `gorm:"not null;size:255;uniqueIndex:idx_saved_keyword_item" json:"keyword"`
	Tags         string    `gorm:"size:512" json:"tags"`
	Intent       string    `gorm:"size:32" json:"intent"`
	Volume       int       `json:"volume"`
	KD           int       `json:"kd"`
	CPC          float64   `json:"cpc"`
	Competition  float64   `json:"competition"`
	Results      int64     `json:"results"`
	SerpFeatures string    `gorm:"type:text" json:"-"`
	Trend        string    `gorm:"type:text" json:"-"`
	Found        bool      `json:"found"`
	FetchedAt    time.Time `json:"fetched_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SavedKeywordItem) TableName() string { return "saved_keyword_items" }
