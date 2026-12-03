// Package db initialises the database connection using GORM and runs
// AutoMigrate for all v2 models in development mode.
package db

import (
	"log"
	"strings"
	"time"

	"backend/internal/models"

	glebsqlite "github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Init opens the database connection, runs AutoMigrate for all models in dev,
// and returns the *gorm.DB instance for dependency injection.
func Init(databaseURL string, isDev bool) *gorm.DB {
	gormCfg := &gorm.Config{}
	if isDev {
		gormCfg.Logger = logger.Default.LogMode(logger.Info)
	} else {
		gormCfg.Logger = logger.Default.LogMode(logger.Error)
	}

	var db *gorm.DB
	var err error

	if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
		// PostgreSQL (production)
		db, err = gorm.Open(postgres.Open(databaseURL), gormCfg)
	} else {
		// SQLite (development) — uses pure-Go driver, no CGO required
		dsn := strings.TrimPrefix(databaseURL, "file:")
		if dsn == "" {
			dsn = "dmtool.db"
		}
		db, err = gorm.Open(glebsqlite.Open(dsn), gormCfg)
	}
	if err != nil {
		log.Fatalf("[db] failed to connect to database: %v", err)
	}

	// Configure connection pool. Bounds the in-flight DB load and lets
	// pure-Go SQLite parallelize reads.
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[db] failed to get sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// AutoMigrate all v2 models (dev only; prod uses RunMigrations below).
	if isDev {
		if err := db.AutoMigrate(
			&models.User{},
			&models.RefreshToken{},
			&models.Project{},
			&models.OAuthCredential{},
			&models.Metric{},
			&models.SocialMetric{},
			&models.Insight{},
			&models.Task{},
			&models.SEOIssue{},
			&models.KeywordResult{},
			&models.GSCBreakdown{},
			&models.VendorDomainSnapshot{},
			&models.VendorAIVisibilitySnapshot{},
			&models.VendorKeywordGapSnapshot{},
			&models.VendorDomainCompareSnapshot{},
			&models.VendorContentGapSnapshot{},
			&models.VendorCitationGapSnapshot{},
			&models.VendorBacklinkGapSnapshot{},
			&models.VendorKeywordRelatedSnapshot{},
			&models.VendorBacklinkExplorerSnapshot{},
			&models.VendorAIVisibilityGapSnapshot{},
			&models.PositionTrackingCampaign{},
			&models.SiteAuditCampaign{},
			&models.DomainOverviewRequest{},
			&models.OrganicRankingsRequest{},
			&models.TopPagesRequest{},
			&models.VendorTopPagesSnapshot{},
			&models.KeywordOverviewRequest{},
			&models.VendorKeywordOverviewSnapshot{},
			&models.KeywordMagicRequest{},
			&models.VendorKeywordMagicSnapshot{},
			&models.KeywordStrategyRequest{},
			&models.KeywordStrategyRefresh{},
			&models.KeywordStrategyList{},
			&models.SavedKeywordRequest{},
			&models.SavedKeywordRefresh{},
			&models.SavedKeywordList{},
			&models.SavedKeywordItem{},
			&models.TopicResearchRequest{},
			&models.VendorTopicResearchSnapshot{},
			&models.ContentTemplateRequest{},
			&models.VendorContentTemplateSnapshot{},
			&models.SEOContentTemplate{},
			&models.SWADocument{},
			&models.SWAWordUse{},
			&models.BacklinkAnalyticsRequest{},
			&models.ReferringDomainsRequest{},
			&models.BacklinkAuditRequest{},
			&models.VendorBacklinkAnalyticsSnapshot{},
			&models.BacklinkAuditCampaign{},
			&models.BacklinkAuditItem{},
			&models.PageInspectRequest{},
			&models.VendorPageInspectSnapshot{},
			&models.DomainRankRequest{},
			&models.PromptResearchRequest{},
			&models.VendorPromptResearchSnapshot{},
			&models.BrandPerformanceRequest{},
			&models.ContentToolkitRequest{},
			&models.VendorContentToolkitSnapshot{},
			&models.ContentToolkitDraft{},
			&models.SocialTrackerRequest{},
			&models.VendorSocialTrackerSnapshot{},
			&models.SocialTrackerProfile{},

			&models.Plan{},
			&models.Subscription{},
			&models.UserPreference{},
			&models.AdminAuditLog{},
			&models.Permission{},
			&models.Role{},
			&models.RolePermission{},
		); err != nil {
			log.Fatalf("[db] AutoMigrate failed: %v", err)
		}
		log.Println("[db] AutoMigrate completed successfully")
	}

	// Production schema migration. Runs in every environment, not gated
	// by APP_ENV. Idempotent: re-runs are no-ops on tables AutoMigrate
	// (dev) or a prior RunMigrations (prod) already created.
	if err := RunMigrations(db); err != nil {
		log.Fatalf("[db] RunMigrations failed: %v", err)
	}

	log.Println("[db] Database connection established")
	return db
}

// Ping checks that the database is reachable (used by health check endpoint).
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
