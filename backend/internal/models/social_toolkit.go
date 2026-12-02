package models

import "time"

// SocialTrackerRequest is one billed Social Tracker analyze.
type SocialTrackerRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Handle    string    `gorm:"not null;size:255" json:"handle"`
	Platform  string    `gorm:"not null;size:32" json:"platform"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

func (SocialTrackerRequest) TableName() string { return "social_tracker_requests" }

// VendorSocialTrackerSnapshot caches a live competitor lookup. Shared across users.
type VendorSocialTrackerSnapshot struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Platform  string    `gorm:"not null;size:32;uniqueIndex:idx_vendor_social_tracker" json:"platform"`
	Handle    string    `gorm:"not null;size:255;uniqueIndex:idx_vendor_social_tracker" json:"handle"`
	Source    string    `gorm:"not null;size:64" json:"source"`
	Payload   string    `gorm:"type:text" json:"-"`
	FetchedAt time.Time `json:"fetched_at"`
}

func (VendorSocialTrackerSnapshot) TableName() string { return "vendor_social_tracker_snapshots" }

// SocialTrackerProfile is a competitor handle the user added to Social Tracker.
type SocialTrackerProfile struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ProjectID uint      `gorm:"not null;uniqueIndex:idx_social_tracker_profile" json:"project_id"`
	Platform  string    `gorm:"not null;size:32;uniqueIndex:idx_social_tracker_profile" json:"platform"`
	Handle    string    `gorm:"not null;size:255;uniqueIndex:idx_social_tracker_profile" json:"handle"`
	CreatedAt time.Time `json:"created_at"`
}

func (SocialTrackerProfile) TableName() string { return "social_tracker_profiles" }
