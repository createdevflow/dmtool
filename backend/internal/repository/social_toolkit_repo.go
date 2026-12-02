package repository

import (
	"errors"
	"time"

	"backend/internal/models"

	"gorm.io/gorm"
)

// SocialToolkitRepository persists Social Tracker profiles, request counts, and snapshots.
type SocialToolkitRepository interface {
	CountTrackerRequests(userID uint, since time.Time) (int, error)
	InsertTrackerRequest(userID uint, handle, platform string) error
	FindTrackerSnapshot(platform, handle string) (*models.VendorSocialTrackerSnapshot, error)
	SaveTrackerSnapshot(row *models.VendorSocialTrackerSnapshot) error
	ListTrackerProfiles(userID, projectID uint) ([]models.SocialTrackerProfile, error)
	SaveTrackerProfile(row *models.SocialTrackerProfile) error
	DeleteTrackerProfile(id, userID, projectID uint) error
	CountScheduledThisMonth(projectID uint, monthStart, nextMonth time.Time) (int, error)
}

type gormSocialToolkitRepository struct {
	db *gorm.DB
}

func NewSocialToolkitRepository(db *gorm.DB) SocialToolkitRepository {
	return &gormSocialToolkitRepository{db: db}
}

func (r *gormSocialToolkitRepository) CountTrackerRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.SocialTrackerRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSocialToolkitRepository) InsertTrackerRequest(userID uint, handle, platform string) error {
	return r.db.Create(&models.SocialTrackerRequest{
		UserID:   userID,
		Handle:   handle,
		Platform: platform,
	}).Error
}

func (r *gormSocialToolkitRepository) FindTrackerSnapshot(platform, handle string) (*models.VendorSocialTrackerSnapshot, error) {
	var row models.VendorSocialTrackerSnapshot
	err := r.db.Where("platform = ? AND handle = ?", platform, handle).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSocialToolkitRepository) SaveTrackerSnapshot(row *models.VendorSocialTrackerSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorSocialTrackerSnapshot
	err := r.db.Where("platform = ? AND handle = ?", row.Platform, row.Handle).First(&existing).Error
	if err == nil {
		existing.Source = row.Source
		existing.Payload = row.Payload
		existing.FetchedAt = row.FetchedAt
		return r.db.Save(&existing).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(row).Error
}

func (r *gormSocialToolkitRepository) ListTrackerProfiles(userID, projectID uint) ([]models.SocialTrackerProfile, error) {
	var rows []models.SocialTrackerProfile
	err := r.db.Where("user_id = ? AND project_id = ?", userID, projectID).
		Order("created_at ASC").Find(&rows).Error
	return rows, err
}

func (r *gormSocialToolkitRepository) SaveTrackerProfile(row *models.SocialTrackerProfile) error {
	if row == nil {
		return nil
	}
	var existing models.SocialTrackerProfile
	err := r.db.Where("project_id = ? AND platform = ? AND handle = ?", row.ProjectID, row.Platform, row.Handle).
		First(&existing).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(row).Error
}

func (r *gormSocialToolkitRepository) DeleteTrackerProfile(id, userID, projectID uint) error {
	return r.db.Where("id = ? AND user_id = ? AND project_id = ?", id, userID, projectID).
		Delete(&models.SocialTrackerProfile{}).Error
}

func (r *gormSocialToolkitRepository) CountScheduledThisMonth(projectID uint, monthStart, nextMonth time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.Task{}).
		Where("project_id = ? AND due_date IS NOT NULL AND due_date >= ? AND due_date < ?", projectID, monthStart, nextMonth).
		Count(&n).Error
	return int(n), err
}
