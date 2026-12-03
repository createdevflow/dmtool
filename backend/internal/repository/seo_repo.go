// Package repository provides SEO and keyword persistence operations.
package repository

import (
	"errors"
	"time"

	"backend/internal/models"

	"gorm.io/gorm"
)

// SEORepository manages SEO issues and keyword results.
type SEORepository interface {
	CreateIssue(issue *models.SEOIssue) error
	ReplaceOpenIssues(projectID uint, issues []models.SEOIssue) error
	FindOpenIssues(projectID uint, severity string) ([]models.SEOIssue, error)
	ResolveIssue(id, projectID uint) error

	UpsertKeywords(results []models.KeywordResult) error
	FindKeywords(projectID uint, seed string) ([]models.KeywordResult, bool, error)

	ReplaceDimension(projectID uint, dimension string, rows []models.GSCBreakdown) error
	FindBreakdowns(projectID uint, dimension string) ([]models.GSCBreakdown, error)

	FindVendorDomainSnapshot(domain string, locationCode int, languageCode string) (*models.VendorDomainSnapshot, error)
	SaveVendorDomainSnapshot(row *models.VendorDomainSnapshot) error

	FindVendorAIVisibilitySnapshot(domain string, locationCode int, languageCode string) (*models.VendorAIVisibilitySnapshot, error)
	SaveVendorAIVisibilitySnapshot(row *models.VendorAIVisibilitySnapshot) error

	FindVendorKeywordGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorKeywordGapSnapshot, error)
	SaveVendorKeywordGapSnapshot(row *models.VendorKeywordGapSnapshot) error

	FindVendorDomainCompareSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorDomainCompareSnapshot, error)
	SaveVendorDomainCompareSnapshot(row *models.VendorDomainCompareSnapshot) error

	FindVendorContentGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorContentGapSnapshot, error)
	SaveVendorContentGapSnapshot(row *models.VendorContentGapSnapshot) error

	FindVendorCitationGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorCitationGapSnapshot, error)
	SaveVendorCitationGapSnapshot(row *models.VendorCitationGapSnapshot) error

	FindVendorBacklinkGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorBacklinkGapSnapshot, error)
	SaveVendorBacklinkGapSnapshot(row *models.VendorBacklinkGapSnapshot) error

	FindVendorKeywordRelatedSnapshot(seed string, locationCode int, languageCode string) (*models.VendorKeywordRelatedSnapshot, error)
	SaveVendorKeywordRelatedSnapshot(row *models.VendorKeywordRelatedSnapshot) error

	FindVendorBacklinkExplorerSnapshot(domain string, locationCode int, languageCode string) (*models.VendorBacklinkExplorerSnapshot, error)
	SaveVendorBacklinkExplorerSnapshot(row *models.VendorBacklinkExplorerSnapshot) error

	FindVendorAIVisibilityGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorAIVisibilityGapSnapshot, error)
	SaveVendorAIVisibilityGapSnapshot(row *models.VendorAIVisibilityGapSnapshot) error

	FindPositionTrackingCampaign(projectID uint) (*models.PositionTrackingCampaign, error)
	SavePositionTrackingCampaign(row *models.PositionTrackingCampaign) error
	CountPositionTrackingWebsites(userID uint) (int, error)
	ListPositionTrackingCampaignsByUser(userID uint) ([]models.PositionTrackingCampaign, error)
	FindPlanCodeByUser(userID uint) (string, error)

	FindSiteAuditCampaign(projectID uint) (*models.SiteAuditCampaign, error)
	SaveSiteAuditCampaign(row *models.SiteAuditCampaign) error
	CountSiteAuditWebsites(userID uint) (int, error)
	ListSiteAuditCampaignsByUser(userID uint) ([]models.SiteAuditCampaign, error)

	CountDomainOverviewRequests(userID uint, since time.Time) (int, error)
	InsertDomainOverviewRequest(userID uint, domain string) error

	CountOrganicRankingsRequests(userID uint, since time.Time) (int, error)
	InsertOrganicRankingsRequest(userID uint, domain string) error

	CountTopPagesRequests(userID uint, since time.Time) (int, error)
	InsertTopPagesRequest(userID uint, domain string) error
	FindVendorTopPagesSnapshot(domain string, locationCode int, languageCode string) (*models.VendorTopPagesSnapshot, error)
	SaveVendorTopPagesSnapshot(row *models.VendorTopPagesSnapshot) error

	CountKeywordOverviewRequests(userID uint, since time.Time) (int, error)
	InsertKeywordOverviewRequest(userID uint, keyword string) error
	FindVendorKeywordOverviewSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorKeywordOverviewSnapshot, error)
	SaveVendorKeywordOverviewSnapshot(row *models.VendorKeywordOverviewSnapshot) error

	CountKeywordMagicRequests(userID uint, since time.Time) (int, error)
	InsertKeywordMagicRequest(userID uint, keyword string) error
	FindVendorKeywordMagicSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorKeywordMagicSnapshot, error)
	SaveVendorKeywordMagicSnapshot(row *models.VendorKeywordMagicSnapshot) error

	CountKeywordStrategyRequests(userID uint, since time.Time) (int, error)
	InsertKeywordStrategyRequest(userID uint, seeds string) error
	SumKeywordStrategyRefreshUnits(userID uint, since time.Time) (int, error)
	InsertKeywordStrategyRefresh(userID uint, units int) error
	ListKeywordStrategyLists(userID, projectID uint) ([]models.KeywordStrategyList, error)
	FindKeywordStrategyList(id, userID uint) (*models.KeywordStrategyList, error)
	SaveKeywordStrategyList(row *models.KeywordStrategyList) error

	CountSavedKeywordRequests(userID uint, since time.Time) (int, error)
	InsertSavedKeywordRequest(userID uint, keywords string) error
	SumSavedKeywordRefreshUnits(userID uint, since time.Time) (int, error)
	InsertSavedKeywordRefresh(userID uint, units int) error
	ListSavedKeywordLists(userID, projectID uint) ([]models.SavedKeywordList, error)
	FindSavedKeywordList(id, userID uint) (*models.SavedKeywordList, error)
	SaveSavedKeywordList(row *models.SavedKeywordList) error
	ListSavedKeywordItems(listID, userID uint) ([]models.SavedKeywordItem, error)
	SaveSavedKeywordItem(row *models.SavedKeywordItem) error

	CountTopicResearchRequests(userID uint) (int, error)
	InsertTopicResearchRequest(userID uint, keyword, competitor string) error
	FindVendorTopicResearchSnapshot(keyword, competitor string, locationCode int, languageCode string) (*models.VendorTopicResearchSnapshot, error)
	SaveVendorTopicResearchSnapshot(row *models.VendorTopicResearchSnapshot) error

	CountContentTemplateRequests(userID uint) (int, error)
	SumContentTemplateUnits(userID uint, since time.Time) (int, error)
	InsertContentTemplateRequest(userID uint, keywords string, units int) error
	FindVendorContentTemplateSnapshot(keywordKey, device string, locationCode int, languageCode string) (*models.VendorContentTemplateSnapshot, error)
	SaveVendorContentTemplateSnapshot(row *models.VendorContentTemplateSnapshot) error
	SaveSEOContentTemplate(row *models.SEOContentTemplate) error
	FindSEOContentTemplate(id, userID uint) (*models.SEOContentTemplate, error)
	ListSEOContentTemplates(userID, projectID uint) ([]models.SEOContentTemplate, error)

	CountSWADocuments(userID uint) (int, error)
	ListSWADocuments(userID, projectID uint) ([]models.SWADocument, error)
	FindSWADocument(id, userID uint) (*models.SWADocument, error)
	SaveSWADocument(row *models.SWADocument) error
	SumSWAWords(userID uint, since *time.Time) (int, error)
	InsertSWAWordUse(userID uint, words int) error

	CountBacklinkAnalyticsRequests(userID uint, since time.Time) (int, error)
	InsertBacklinkAnalyticsRequest(userID uint, domain string) error
	FindVendorBacklinkAnalyticsSnapshot(domain string, locationCode int, languageCode string) (*models.VendorBacklinkAnalyticsSnapshot, error)
	SaveVendorBacklinkAnalyticsSnapshot(row *models.VendorBacklinkAnalyticsSnapshot) error

	CountReferringDomainsRequests(userID uint, since time.Time) (int, error)
	InsertReferringDomainsRequest(userID uint, domain string) error

	CountBacklinkAuditRequests(userID uint, since time.Time) (int, error)
	InsertBacklinkAuditRequest(userID, projectID uint, domain string) error
	FindBacklinkAuditCampaign(projectID uint, domain string) (*models.BacklinkAuditCampaign, error)
	SaveBacklinkAuditCampaign(row *models.BacklinkAuditCampaign) error
	ListBacklinkAuditItems(userID, projectID uint, domain string) ([]models.BacklinkAuditItem, error)
	SaveBacklinkAuditItem(row *models.BacklinkAuditItem) error
	DeleteBacklinkAuditItem(id, userID uint) error

	CountPageInspectRequests(userID uint, since time.Time) (int, error)
	InsertPageInspectRequest(userID uint, pageURL string) error
	FindVendorPageInspectSnapshot(pageURL string) (*models.VendorPageInspectSnapshot, error)
	SaveVendorPageInspectSnapshot(row *models.VendorPageInspectSnapshot) error

	CountDomainRankRequests(userID uint, since time.Time) (int, error)
	InsertDomainRankRequest(userID uint, domain string) error

	CountPromptResearchRequests(userID uint, since time.Time) (int, error)
	InsertPromptResearchRequest(userID uint, keyword string) error
	FindVendorPromptResearchSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorPromptResearchSnapshot, error)
	SaveVendorPromptResearchSnapshot(row *models.VendorPromptResearchSnapshot) error

	CountBrandPerformanceRequests(userID uint, since time.Time) (int, error)
	InsertBrandPerformanceRequest(userID uint, domain string) error

	CountContentToolkitRequests(userID uint, since time.Time) (int, error)
	CountContentToolkitLLMRequests(userID uint, since time.Time) (int, error)
	InsertContentToolkitRequest(userID uint, kind, seed string) error
	FindVendorContentToolkitSnapshot(kind, keyword string, locationCode int, languageCode string) (*models.VendorContentToolkitSnapshot, error)
	SaveVendorContentToolkitSnapshot(row *models.VendorContentToolkitSnapshot) error
	ListContentToolkitDrafts(userID, projectID uint, limit int) ([]models.ContentToolkitDraft, error)
	SaveContentToolkitDraft(row *models.ContentToolkitDraft) error
}

type gormSEORepository struct {
	db *gorm.DB
}

// NewSEORepository returns a new GORM-backed SEORepository.
func NewSEORepository(db *gorm.DB) SEORepository {
	return &gormSEORepository{db: db}
}

func (r *gormSEORepository) CreateIssue(issue *models.SEOIssue) error {
	return r.db.Create(issue).Error
}

// ReplaceOpenIssues deletes open issues for the project and inserts this run's
// findings so a re-audit does not inflate the open count.
func (r *gormSEORepository) ReplaceOpenIssues(projectID uint, issues []models.SEOIssue) error {
	if err := r.db.Where("project_id = ? AND resolved_at IS NULL", projectID).
		Delete(&models.SEOIssue{}).Error; err != nil {
		return err
	}
	if len(issues) == 0 {
		return nil
	}
	return r.db.Create(&issues).Error
}

// FindOpenIssues returns all unresolved SEO issues, optionally filtered by severity.
func (r *gormSEORepository) FindOpenIssues(projectID uint, severity string) ([]models.SEOIssue, error) {
	var issues []models.SEOIssue
	q := r.db.Where("project_id = ? AND resolved_at IS NULL", projectID)
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	err := q.Order("CASE severity WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END").Find(&issues).Error
	return issues, err
}

// ResolveIssue sets resolved_at to now for an issue owned by the given project.
func (r *gormSEORepository) ResolveIssue(id, projectID uint) error {
	now := time.Now()
	return r.db.Model(&models.SEOIssue{}).
		Where("id = ? AND project_id = ?", id, projectID).
		Update("resolved_at", &now).Error
}

// UpsertKeywords batch-inserts keyword results (replaces on same project+keyword).
func (r *gormSEORepository) UpsertKeywords(results []models.KeywordResult) error {
	return r.db.Save(&results).Error
}

// FindKeywords returns cached keyword results for a project.
// An empty seed returns every keyword for the project (used by Rank Tracking).
// The bool return indicates whether the cache is still valid (< 24 hours old).
func (r *gormSEORepository) FindKeywords(projectID uint, seed string) ([]models.KeywordResult, bool, error) {
	var results []models.KeywordResult
	q := r.db.Where("project_id = ?", projectID)
	if seed != "" {
		q = q.Where("seed = ?", seed)
	}
	err := q.Find(&results).Error
	if err != nil || len(results) == 0 {
		return nil, false, err
	}
	fresh := time.Since(results[0].UpdatedAt) < 24*time.Hour
	return results, fresh, nil
}

// ReplaceDimension deletes stored GSC rows for one dimension and inserts this fetch.
// An empty rows slice clears that dimension (successful empty GSC response).
func (r *gormSEORepository) ReplaceDimension(projectID uint, dimension string, rows []models.GSCBreakdown) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ? AND dimension = ?", projectID, dimension).
			Delete(&models.GSCBreakdown{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for i := range rows {
			rows[i].ProjectID = projectID
			rows[i].Dimension = dimension
		}
		return tx.Create(&rows).Error
	})
}

// FindBreakdowns returns GSC dimension rows, highest clicks first.
// Empty dimension returns every stored dimension for the project.
func (r *gormSEORepository) FindBreakdowns(projectID uint, dimension string) ([]models.GSCBreakdown, error) {
	var rows []models.GSCBreakdown
	q := r.db.Where("project_id = ?", projectID)
	if dimension != "" {
		q = q.Where("dimension = ?", dimension)
	}
	err := q.Order("clicks DESC").Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindVendorDomainSnapshot(domain string, locationCode int, languageCode string) (*models.VendorDomainSnapshot, error) {
	var row models.VendorDomainSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", domain, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorDomainSnapshot(row *models.VendorDomainSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorDomainSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", row.Domain, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorAIVisibilitySnapshot(domain string, locationCode int, languageCode string) (*models.VendorAIVisibilitySnapshot, error) {
	var row models.VendorAIVisibilitySnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", domain, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorAIVisibilitySnapshot(row *models.VendorAIVisibilitySnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorAIVisibilitySnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", row.Domain, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorKeywordGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorKeywordGapSnapshot, error) {
	var row models.VendorKeywordGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorKeywordGapSnapshot(row *models.VendorKeywordGapSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorKeywordGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorDomainCompareSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorDomainCompareSnapshot, error) {
	var row models.VendorDomainCompareSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorDomainCompareSnapshot(row *models.VendorDomainCompareSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorDomainCompareSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorContentGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorContentGapSnapshot, error) {
	var row models.VendorContentGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorContentGapSnapshot(row *models.VendorContentGapSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorContentGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorCitationGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorCitationGapSnapshot, error) {
	var row models.VendorCitationGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorCitationGapSnapshot(row *models.VendorCitationGapSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorCitationGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorBacklinkGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorBacklinkGapSnapshot, error) {
	var row models.VendorBacklinkGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorBacklinkGapSnapshot(row *models.VendorBacklinkGapSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorBacklinkGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorKeywordRelatedSnapshot(seed string, locationCode int, languageCode string) (*models.VendorKeywordRelatedSnapshot, error) {
	var row models.VendorKeywordRelatedSnapshot
	err := r.db.Where("seed = ? AND location_code = ? AND language_code = ?", seed, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorKeywordRelatedSnapshot(row *models.VendorKeywordRelatedSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorKeywordRelatedSnapshot
	err := r.db.Where("seed = ? AND location_code = ? AND language_code = ?", row.Seed, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorBacklinkExplorerSnapshot(domain string, locationCode int, languageCode string) (*models.VendorBacklinkExplorerSnapshot, error) {
	var row models.VendorBacklinkExplorerSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", domain, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorBacklinkExplorerSnapshot(row *models.VendorBacklinkExplorerSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorBacklinkExplorerSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", row.Domain, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindVendorAIVisibilityGapSnapshot(target, competitor string, locationCode int, languageCode string) (*models.VendorAIVisibilityGapSnapshot, error) {
	var row models.VendorAIVisibilityGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", target, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorAIVisibilityGapSnapshot(row *models.VendorAIVisibilityGapSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorAIVisibilityGapSnapshot
	err := r.db.Where("target = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Target, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) FindPositionTrackingCampaign(projectID uint) (*models.PositionTrackingCampaign, error) {
	var row models.PositionTrackingCampaign
	err := r.db.Where("project_id = ?", projectID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SavePositionTrackingCampaign(row *models.PositionTrackingCampaign) error {
	if row == nil {
		return nil
	}
	if row.ID != 0 {
		return r.db.Save(row).Error
	}
	var existing models.PositionTrackingCampaign
	err := r.db.Where("project_id = ?", row.ProjectID).First(&existing).Error
	if err == nil {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
		return r.db.Save(row).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(row).Error
}

func (r *gormSEORepository) CountPositionTrackingWebsites(userID uint) (int, error) {
	var n int64
	err := r.db.Table("position_tracking_campaigns").
		Joins("JOIN projects ON projects.id = position_tracking_campaigns.project_id").
		Where("projects.user_id = ? AND projects.deleted_at IS NULL", userID).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) ListPositionTrackingCampaignsByUser(userID uint) ([]models.PositionTrackingCampaign, error) {
	var rows []models.PositionTrackingCampaign
	err := r.db.Joins("JOIN projects ON projects.id = position_tracking_campaigns.project_id").
		Where("projects.user_id = ? AND projects.deleted_at IS NULL", userID).
		Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindSiteAuditCampaign(projectID uint) (*models.SiteAuditCampaign, error) {
	var row models.SiteAuditCampaign
	err := r.db.Where("project_id = ?", projectID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveSiteAuditCampaign(row *models.SiteAuditCampaign) error {
	if row == nil {
		return nil
	}
	if row.ID != 0 {
		return r.db.Save(row).Error
	}
	var existing models.SiteAuditCampaign
	err := r.db.Where("project_id = ?", row.ProjectID).First(&existing).Error
	if err == nil {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
		return r.db.Save(row).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(row).Error
}

func (r *gormSEORepository) CountSiteAuditWebsites(userID uint) (int, error) {
	var n int64
	err := r.db.Table("site_audit_campaigns").
		Joins("JOIN projects ON projects.id = site_audit_campaigns.project_id").
		Where("projects.user_id = ? AND projects.deleted_at IS NULL", userID).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) ListSiteAuditCampaignsByUser(userID uint) ([]models.SiteAuditCampaign, error) {
	var rows []models.SiteAuditCampaign
	err := r.db.Joins("JOIN projects ON projects.id = site_audit_campaigns.project_id").
		Where("projects.user_id = ? AND projects.deleted_at IS NULL", userID).
		Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindPlanCodeByUser(userID uint) (string, error) {
	var code string
	err := r.db.Table("subscriptions").
		Select("plan_code").
		Where("user_id = ? AND status = ?", userID, models.SubscriptionStatusActive).
		Order("id DESC").
		Limit(1).
		Scan(&code).Error
	if err != nil {
		return "", err
	}
	if code == "" {
		return models.PlanCodeFree, nil
	}
	return code, nil
}

func (r *gormSEORepository) CountDomainOverviewRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.DomainOverviewRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertDomainOverviewRequest(userID uint, domain string) error {
	return r.db.Create(&models.DomainOverviewRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) CountOrganicRankingsRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.OrganicRankingsRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertOrganicRankingsRequest(userID uint, domain string) error {
	return r.db.Create(&models.OrganicRankingsRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) CountTopPagesRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.TopPagesRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertTopPagesRequest(userID uint, domain string) error {
	return r.db.Create(&models.TopPagesRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) FindVendorTopPagesSnapshot(domain string, locationCode int, languageCode string) (*models.VendorTopPagesSnapshot, error) {
	var row models.VendorTopPagesSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", domain, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorTopPagesSnapshot(row *models.VendorTopPagesSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorTopPagesSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", row.Domain, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountKeywordOverviewRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.KeywordOverviewRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertKeywordOverviewRequest(userID uint, keyword string) error {
	return r.db.Create(&models.KeywordOverviewRequest{UserID: userID, Keyword: keyword}).Error
}

func (r *gormSEORepository) FindVendorKeywordOverviewSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorKeywordOverviewSnapshot, error) {
	var row models.VendorKeywordOverviewSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", keyword, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorKeywordOverviewSnapshot(row *models.VendorKeywordOverviewSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorKeywordOverviewSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", row.Keyword, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountKeywordMagicRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.KeywordMagicRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertKeywordMagicRequest(userID uint, keyword string) error {
	return r.db.Create(&models.KeywordMagicRequest{UserID: userID, Keyword: keyword}).Error
}

func (r *gormSEORepository) FindVendorKeywordMagicSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorKeywordMagicSnapshot, error) {
	var row models.VendorKeywordMagicSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", keyword, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorKeywordMagicSnapshot(row *models.VendorKeywordMagicSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorKeywordMagicSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", row.Keyword, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountKeywordStrategyRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.KeywordStrategyRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertKeywordStrategyRequest(userID uint, seeds string) error {
	return r.db.Create(&models.KeywordStrategyRequest{UserID: userID, Seeds: seeds}).Error
}

func (r *gormSEORepository) SumKeywordStrategyRefreshUnits(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.KeywordStrategyRefresh{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Select("COALESCE(SUM(units),0)").
		Scan(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertKeywordStrategyRefresh(userID uint, units int) error {
	if units < 1 {
		units = 1
	}
	return r.db.Create(&models.KeywordStrategyRefresh{UserID: userID, Units: units}).Error
}

func (r *gormSEORepository) ListKeywordStrategyLists(userID, projectID uint) ([]models.KeywordStrategyList, error) {
	var rows []models.KeywordStrategyList
	err := r.db.Where("user_id = ? AND project_id = ?", userID, projectID).
		Order("id DESC").
		Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindKeywordStrategyList(id, userID uint) (*models.KeywordStrategyList, error) {
	var row models.KeywordStrategyList
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveKeywordStrategyList(row *models.KeywordStrategyList) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) CountSavedKeywordRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.SavedKeywordRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertSavedKeywordRequest(userID uint, keywords string) error {
	return r.db.Create(&models.SavedKeywordRequest{UserID: userID, Keywords: keywords}).Error
}

func (r *gormSEORepository) SumSavedKeywordRefreshUnits(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.SavedKeywordRefresh{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Select("COALESCE(SUM(units),0)").
		Scan(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertSavedKeywordRefresh(userID uint, units int) error {
	if units < 1 {
		units = 1
	}
	return r.db.Create(&models.SavedKeywordRefresh{UserID: userID, Units: units}).Error
}

func (r *gormSEORepository) ListSavedKeywordLists(userID, projectID uint) ([]models.SavedKeywordList, error) {
	var rows []models.SavedKeywordList
	err := r.db.Where("user_id = ? AND project_id = ?", userID, projectID).
		Order("id DESC").
		Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindSavedKeywordList(id, userID uint) (*models.SavedKeywordList, error) {
	var row models.SavedKeywordList
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveSavedKeywordList(row *models.SavedKeywordList) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) ListSavedKeywordItems(listID, userID uint) ([]models.SavedKeywordItem, error) {
	var rows []models.SavedKeywordItem
	err := r.db.Where("list_id = ? AND user_id = ?", listID, userID).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) SaveSavedKeywordItem(row *models.SavedKeywordItem) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) CountTopicResearchRequests(userID uint) (int, error) {
	var n int64
	err := r.db.Model(&models.TopicResearchRequest{}).Where("user_id = ?", userID).Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertTopicResearchRequest(userID uint, keyword, competitor string) error {
	return r.db.Create(&models.TopicResearchRequest{UserID: userID, Keyword: keyword, Competitor: competitor}).Error
}

func (r *gormSEORepository) FindVendorTopicResearchSnapshot(keyword, competitor string, locationCode int, languageCode string) (*models.VendorTopicResearchSnapshot, error) {
	var row models.VendorTopicResearchSnapshot
	err := r.db.Where("keyword = ? AND competitor = ? AND location_code = ? AND language_code = ?", keyword, competitor, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorTopicResearchSnapshot(row *models.VendorTopicResearchSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorTopicResearchSnapshot
	err := r.db.Where("keyword = ? AND competitor = ? AND location_code = ? AND language_code = ?", row.Keyword, row.Competitor, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountContentTemplateRequests(userID uint) (int, error) {
	var n int64
	err := r.db.Model(&models.ContentTemplateRequest{}).Where("user_id = ?", userID).Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) SumContentTemplateUnits(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.ContentTemplateRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Select("COALESCE(SUM(units),0)").
		Scan(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertContentTemplateRequest(userID uint, keywords string, units int) error {
	if units < 1 {
		units = 1
	}
	return r.db.Create(&models.ContentTemplateRequest{UserID: userID, Keywords: keywords, Units: units}).Error
}

func (r *gormSEORepository) FindVendorContentTemplateSnapshot(keywordKey, device string, locationCode int, languageCode string) (*models.VendorContentTemplateSnapshot, error) {
	var row models.VendorContentTemplateSnapshot
	err := r.db.Where("keyword_key = ? AND device = ? AND location_code = ? AND language_code = ?", keywordKey, device, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorContentTemplateSnapshot(row *models.VendorContentTemplateSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorContentTemplateSnapshot
	err := r.db.Where("keyword_key = ? AND device = ? AND location_code = ? AND language_code = ?", row.KeywordKey, row.Device, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) SaveSEOContentTemplate(row *models.SEOContentTemplate) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) FindSEOContentTemplate(id, userID uint) (*models.SEOContentTemplate, error) {
	var row models.SEOContentTemplate
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) ListSEOContentTemplates(userID, projectID uint) ([]models.SEOContentTemplate, error) {
	var rows []models.SEOContentTemplate
	q := r.db.Where("user_id = ?", userID)
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := q.Order("id DESC").Limit(50).Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) CountSWADocuments(userID uint) (int, error) {
	var n int64
	err := r.db.Model(&models.SWADocument{}).Where("user_id = ?", userID).Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) ListSWADocuments(userID, projectID uint) ([]models.SWADocument, error) {
	var rows []models.SWADocument
	q := r.db.Where("user_id = ?", userID)
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := q.Order("updated_at DESC").Limit(50).Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) FindSWADocument(id, userID uint) (*models.SWADocument, error) {
	var row models.SWADocument
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveSWADocument(row *models.SWADocument) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) SumSWAWords(userID uint, since *time.Time) (int, error) {
	var n int64
	q := r.db.Model(&models.SWAWordUse{}).Where("user_id = ?", userID)
	if since != nil {
		q = q.Where("created_at >= ?", *since)
	}
	err := q.Select("COALESCE(SUM(words),0)").Scan(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertSWAWordUse(userID uint, words int) error {
	if words < 1 {
		words = 1
	}
	return r.db.Create(&models.SWAWordUse{UserID: userID, Words: words}).Error
}

func (r *gormSEORepository) CountBacklinkAnalyticsRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.BacklinkAnalyticsRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertBacklinkAnalyticsRequest(userID uint, domain string) error {
	return r.db.Create(&models.BacklinkAnalyticsRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) FindVendorBacklinkAnalyticsSnapshot(domain string, locationCode int, languageCode string) (*models.VendorBacklinkAnalyticsSnapshot, error) {
	var row models.VendorBacklinkAnalyticsSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", domain, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorBacklinkAnalyticsSnapshot(row *models.VendorBacklinkAnalyticsSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorBacklinkAnalyticsSnapshot
	err := r.db.Where("domain = ? AND location_code = ? AND language_code = ?", row.Domain, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountReferringDomainsRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.ReferringDomainsRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertReferringDomainsRequest(userID uint, domain string) error {
	return r.db.Create(&models.ReferringDomainsRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) CountBacklinkAuditRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.BacklinkAuditRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertBacklinkAuditRequest(userID, projectID uint, domain string) error {
	return r.db.Create(&models.BacklinkAuditRequest{UserID: userID, ProjectID: projectID, Domain: domain}).Error
}

func (r *gormSEORepository) FindBacklinkAuditCampaign(projectID uint, domain string) (*models.BacklinkAuditCampaign, error) {
	var row models.BacklinkAuditCampaign
	err := r.db.Where("project_id = ? AND domain = ?", projectID, domain).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveBacklinkAuditCampaign(row *models.BacklinkAuditCampaign) error {
	if row == nil {
		return nil
	}
	var existing models.BacklinkAuditCampaign
	err := r.db.Where("project_id = ? AND domain = ?", row.ProjectID, row.Domain).First(&existing).Error
	if err == nil {
		existing.Scope = row.Scope
		existing.BrandName = row.BrandName
		existing.Categories = row.Categories
		existing.Countries = row.Countries
		existing.UserID = row.UserID
		return r.db.Save(&existing).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(row).Error
}

func (r *gormSEORepository) ListBacklinkAuditItems(userID, projectID uint, domain string) ([]models.BacklinkAuditItem, error) {
	var rows []models.BacklinkAuditItem
	err := r.db.Where("user_id = ? AND project_id = ? AND domain = ?", userID, projectID, domain).
		Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) SaveBacklinkAuditItem(row *models.BacklinkAuditItem) error {
	if row == nil {
		return nil
	}
	if row.ID == 0 {
		return r.db.Create(row).Error
	}
	return r.db.Save(row).Error
}

func (r *gormSEORepository) DeleteBacklinkAuditItem(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.BacklinkAuditItem{}).Error
}

func (r *gormSEORepository) CountPageInspectRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.PageInspectRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertPageInspectRequest(userID uint, pageURL string) error {
	return r.db.Create(&models.PageInspectRequest{UserID: userID, URL: pageURL}).Error
}

func (r *gormSEORepository) FindVendorPageInspectSnapshot(pageURL string) (*models.VendorPageInspectSnapshot, error) {
	var row models.VendorPageInspectSnapshot
	err := r.db.Where("url = ?", pageURL).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorPageInspectSnapshot(row *models.VendorPageInspectSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorPageInspectSnapshot
	err := r.db.Where("url = ?", row.URL).First(&existing).Error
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

func (r *gormSEORepository) CountDomainRankRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.DomainRankRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertDomainRankRequest(userID uint, domain string) error {
	return r.db.Create(&models.DomainRankRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) CountPromptResearchRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.PromptResearchRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertPromptResearchRequest(userID uint, keyword string) error {
	return r.db.Create(&models.PromptResearchRequest{UserID: userID, Keyword: keyword}).Error
}

func (r *gormSEORepository) FindVendorPromptResearchSnapshot(keyword string, locationCode int, languageCode string) (*models.VendorPromptResearchSnapshot, error) {
	var row models.VendorPromptResearchSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", keyword, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorPromptResearchSnapshot(row *models.VendorPromptResearchSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorPromptResearchSnapshot
	err := r.db.Where("keyword = ? AND location_code = ? AND language_code = ?", row.Keyword, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) CountBrandPerformanceRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.BrandPerformanceRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertBrandPerformanceRequest(userID uint, domain string) error {
	return r.db.Create(&models.BrandPerformanceRequest{UserID: userID, Domain: domain}).Error
}

func (r *gormSEORepository) CountContentToolkitRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.ContentToolkitRequest{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) CountContentToolkitLLMRequests(userID uint, since time.Time) (int, error) {
	var n int64
	err := r.db.Model(&models.ContentToolkitRequest{}).
		Where("user_id = ? AND created_at >= ? AND kind IN ?", userID, since, []string{"article", "repurpose"}).
		Count(&n).Error
	return int(n), err
}

func (r *gormSEORepository) InsertContentToolkitRequest(userID uint, kind, seed string) error {
	return r.db.Create(&models.ContentToolkitRequest{UserID: userID, Kind: kind, Seed: seed}).Error
}

func (r *gormSEORepository) FindVendorContentToolkitSnapshot(kind, keyword string, locationCode int, languageCode string) (*models.VendorContentToolkitSnapshot, error) {
	var row models.VendorContentToolkitSnapshot
	err := r.db.Where("kind = ? AND keyword = ? AND location_code = ? AND language_code = ?", kind, keyword, locationCode, languageCode).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *gormSEORepository) SaveVendorContentToolkitSnapshot(row *models.VendorContentToolkitSnapshot) error {
	if row == nil {
		return nil
	}
	var existing models.VendorContentToolkitSnapshot
	err := r.db.Where("kind = ? AND keyword = ? AND location_code = ? AND language_code = ?", row.Kind, row.Keyword, row.LocationCode, row.LanguageCode).
		First(&existing).Error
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

func (r *gormSEORepository) ListContentToolkitDrafts(userID, projectID uint, limit int) ([]models.ContentToolkitDraft, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []models.ContentToolkitDraft
	q := r.db.Where("user_id = ?", userID)
	if projectID > 0 {
		q = q.Where("project_id = ?", projectID)
	}
	err := q.Order("updated_at desc").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *gormSEORepository) SaveContentToolkitDraft(row *models.ContentToolkitDraft) error {
	if row == nil {
		return nil
	}
	return r.db.Create(row).Error
}
