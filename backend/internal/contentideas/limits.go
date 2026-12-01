// Package contentideas holds Semrush-aligned Content Ideas plan limits and reports.
package contentideas

import "backend/internal/models"

// TopicLimits mirrors Semrush Topic Research caps.
// SearchesLifetime 0 means unlimited. ResultsPerReport is the Labs fetch we run.
type TopicLimits struct {
	PlanLabel        string `json:"plan_label"`
	PlanCode         string `json:"plan_code"`
	SearchesLifetime int    `json:"searches_lifetime"`
	ResultsPerReport int    `json:"results_per_report"`
	ExportCSV        bool   `json:"export_csv"`
	Unlimited        bool   `json:"unlimited"`
}

// TemplateLimits mirrors Semrush SEO Content Template + SEO Ideas units.
// TemplatesLifetime 0 means unlimited templates.
type TemplateLimits struct {
	PlanLabel           string `json:"plan_label"`
	PlanCode            string `json:"plan_code"`
	TemplatesLifetime   int    `json:"templates_lifetime"`
	KeywordsPerTemplate int    `json:"keywords_per_template"`
	SEOIdeasPerMonth    int    `json:"seo_ideas_per_month"`
	ExportDoc           bool   `json:"export_doc"`
	Unlimited           bool   `json:"unlimited"`
}

// SWALimits mirrors Semrush SEO Writing Assistant document and Smart Writer caps.
// DocumentsLifetime / SmartWriterWords 0 mean unlimited. Plagiarism stays unimplemented.
type SWALimits struct {
	PlanLabel             string `json:"plan_label"`
	PlanCode              string `json:"plan_code"`
	DocumentsLifetime     int    `json:"documents_lifetime"`
	SmartWriterWords      int    `json:"smart_writer_words"`
	SmartWriterMonthly    bool   `json:"smart_writer_monthly"`
	UnlimitedDocs         bool   `json:"unlimited_docs"`
	PlagiarismImplemented bool   `json:"plagiarism_implemented"`
}

func topicForPlan(planCode string, isAdmin bool) TopicLimits {
	if isAdmin {
		return TopicLimits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), SearchesLifetime: 0, ResultsPerReport: 50, ExportCSV: true, Unlimited: true}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return TopicLimits{PlanLabel: "Pro+", PlanCode: planCode, SearchesLifetime: 0, ResultsPerReport: 50, ExportCSV: true, Unlimited: true}
	case models.PlanCodeProMonthly:
		return TopicLimits{PlanLabel: "SEO", PlanCode: planCode, SearchesLifetime: 2, ResultsPerReport: 50, ExportCSV: true}
	default:
		return TopicLimits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, SearchesLifetime: 2, ResultsPerReport: 10, ExportCSV: false}
	}
}

func templateForPlan(planCode string, isAdmin bool) TemplateLimits {
	if isAdmin {
		return TemplateLimits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), TemplatesLifetime: 0, KeywordsPerTemplate: 30, SEOIdeasPerMonth: 2000, ExportDoc: true, Unlimited: true}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return TemplateLimits{PlanLabel: "Pro+", PlanCode: planCode, TemplatesLifetime: 0, KeywordsPerTemplate: 30, SEOIdeasPerMonth: 800, ExportDoc: true, Unlimited: true}
	case models.PlanCodeProMonthly:
		return TemplateLimits{PlanLabel: "SEO", PlanCode: planCode, TemplatesLifetime: 1, KeywordsPerTemplate: 30, SEOIdeasPerMonth: 500, ExportDoc: true}
	default:
		return TemplateLimits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, TemplatesLifetime: 1, KeywordsPerTemplate: 10, SEOIdeasPerMonth: 10, ExportDoc: false}
	}
}

func swaForPlan(planCode string, isAdmin bool) SWALimits {
	if isAdmin {
		return SWALimits{PlanLabel: "Advanced", PlanCode: planOrFree(planCode), DocumentsLifetime: 0, SmartWriterWords: 2000, SmartWriterMonthly: true, UnlimitedDocs: true}
	}
	switch planCode {
	case models.PlanCodeProYearly:
		return SWALimits{PlanLabel: "Pro+", PlanCode: planCode, DocumentsLifetime: 0, SmartWriterWords: 1000, SmartWriterMonthly: true, UnlimitedDocs: true}
	case models.PlanCodeProMonthly:
		return SWALimits{PlanLabel: "SEO", PlanCode: planCode, DocumentsLifetime: 2, SmartWriterWords: 500, SmartWriterMonthly: false}
	default:
		return SWALimits{PlanLabel: "Free", PlanCode: models.PlanCodeFree, DocumentsLifetime: 2, SmartWriterWords: 500, SmartWriterMonthly: false}
	}
}

// ForPlan returns all three Content Ideas limit sets for a user plan.
func ForPlan(planCode string, isAdmin bool) (TopicLimits, TemplateLimits, SWALimits) {
	return topicForPlan(planCode, isAdmin), templateForPlan(planCode, isAdmin), swaForPlan(planCode, isAdmin)
}

func planOrFree(code string) string {
	if code == "" {
		return models.PlanCodeFree
	}
	return code
}
