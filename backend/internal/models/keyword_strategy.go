package models

import "time"

// KeywordStrategyRequest is one billed Keyword Strategy Builder Create for a user.
type KeywordStrategyRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Seeds     string    `gorm:"not null;size:512" json:"seeds"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (KeywordStrategyRequest) TableName() string { return "keyword_strategy_requests" }

// KeywordStrategyRefresh is one billed metric-refresh unit batch.
type KeywordStrategyRefresh struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Units     int       `gorm:"not null" json:"units"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (KeywordStrategyRefresh) TableName() string { return "keyword_strategy_refreshes" }

// KeywordStrategyList is a stored structured list for a project.
type KeywordStrategyList struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	ProjectID    uint      `gorm:"not null;index" json:"project_id"`
	Name         string    `gorm:"not null;size:255" json:"name"`
	Seeds        string    `gorm:"not null;size:512" json:"seeds"`
	PrimarySeed  string    `gorm:"not null;size:255" json:"primary_seed"`
	KeywordCount int       `json:"keyword_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (KeywordStrategyList) TableName() string { return "keyword_strategy_lists" }
