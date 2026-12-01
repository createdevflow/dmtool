package handlers

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"backend/internal/contentideas"
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// SEOWritingAssistant lists documents and scores the active draft.
func (h *SEOHandler) SEOWritingAssistant(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	projectIDStr := c.Query("project_id")
	if projectIDStr == "" {
		utils.BadRequest(c, "project_id is required", "MISSING_PROJECT_ID")
		return
	}
	projectID, _ := strconv.ParseUint(projectIDStr, 10, 32)
	pid := uint(projectID)
	project, err := h.projectRepo.FindByIDAndUser(pid, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}

	_, _, limits := h.contentIdeasPlan(userID, ptIsAdmin(c))
	usedDocs, usedWords := 0, 0
	if h.seoRepo != nil {
		usedDocs, _ = h.seoRepo.CountSWADocuments(userID)
		usedWords, _ = h.sumSWAWords(userID, limits)
	}
	remainingDocs := limits.DocumentsLifetime - usedDocs
	if limits.UnlimitedDocs {
		remainingDocs = -1
	} else if remainingDocs < 0 {
		remainingDocs = 0
	}
	remainingWords := limits.SmartWriterWords - usedWords
	if remainingWords < 0 {
		remainingWords = 0
	}

	docs := []models.SWADocument{}
	if h.seoRepo != nil {
		docs, _ = h.seoRepo.ListSWADocuments(userID, pid)
	}

	var active *models.SWADocument
	if id, _ := strconv.ParseUint(c.Query("doc_id"), 10, 32); id > 0 && h.seoRepo != nil {
		active, _ = h.seoRepo.FindSWADocument(uint(id), userID)
	}

	title, body, keywords := "", "", []string{}
	templateID := uint(0)
	device := "desktop"
	if active != nil {
		title = active.Title
		body = active.Body
		keywords = parseTemplateKeywords(active.Keywords, 30)
		templateID = active.TemplateID
		if active.Device != "" {
			device = active.Device
		}
	} else {
		keywords = parseTemplateKeywords(c.Query("keywords"), 30)
		if tid, _ := strconv.ParseUint(c.Query("template_id"), 10, 32); tid > 0 {
			templateID = uint(tid)
		}
	}
	if qtid, _ := strconv.ParseUint(c.Query("template_id"), 10, 32); qtid > 0 && templateID == 0 {
		templateID = uint(qtid)
	}

	recommended, wordTarget, readTarget, toneTarget := h.swaTemplateRecs(userID, templateID)
	score := contentideas.ScoreDocument(title, body, keywords, recommended, wordTarget, readTarget, toneTarget)

	savedT := []models.SEOContentTemplate{}
	if h.seoRepo != nil {
		savedT, _ = h.seoRepo.ListSEOContentTemplates(userID, pid)
	}

	utils.Success(c, gin.H{
		"limits":          limits,
		"used_docs":       usedDocs,
		"remaining_docs":  remainingDocs,
		"used_words":      usedWords,
		"remaining_words": remainingWords,
		"openai":          h.openai != nil,
		"document":        swaDocJSON(active),
		"documents":       swaDocsJSON(docs),
		"templates":       savedTemplatesJSON(savedT),
		"keywords":        keywords,
		"template_id":     templateID,
		"device":          device,
		"score":           score,
		"addons": gin.H{
			"status": "not_implemented",
			"label":  "Not implemented",
			"hint":   "Google Docs, WordPress, and Microsoft Word add-ons stay out of this replica. Write in this editor.",
		},
		"message": contentideas.SWAHonesty(),
	}, nil)
}

// SaveSWADocument creates or updates a draft. Creating counts against the lifetime document cap.
func (h *SEOHandler) SaveSWADocument(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req struct {
		ProjectID  uint   `json:"project_id"`
		ID         uint   `json:"id"`
		Title      string `json:"title"`
		Body       string `json:"body"`
		Keywords   string `json:"keywords"`
		TemplateID uint   `json:"template_id"`
		Device     string `json:"device"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProjectID == 0 {
		utils.BadRequest(c, "project_id is required", "VALIDATION_ERROR")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	_, _, limits := h.contentIdeasPlan(userID, ptIsAdmin(c))
	device := strings.ToLower(strings.TrimSpace(req.Device))
	if device != "mobile" {
		device = "desktop"
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Untitled"
	}

	row := &models.SWADocument{
		UserID:     userID,
		ProjectID:  req.ProjectID,
		Title:      title,
		Body:       req.Body,
		Keywords:   req.Keywords,
		TemplateID: req.TemplateID,
		Device:     device,
	}
	if req.ID > 0 && h.seoRepo != nil {
		existing, ferr := h.seoRepo.FindSWADocument(req.ID, userID)
		if ferr != nil || existing == nil {
			utils.NotFound(c, "Document not found")
			return
		}
		existing.Title = title
		existing.Body = req.Body
		existing.Keywords = req.Keywords
		existing.TemplateID = req.TemplateID
		existing.Device = device
		row = existing
	} else {
		usedDocs := 0
		if h.seoRepo != nil {
			usedDocs, _ = h.seoRepo.CountSWADocuments(userID)
		}
		if !limits.UnlimitedDocs && usedDocs >= limits.DocumentsLifetime {
			utils.Forbidden(c, "SEO Writing Assistant document limit reached ("+itoaU(limits.DocumentsLifetime)+" documents on "+limits.PlanLabel+").")
			return
		}
	}
	if h.seoRepo != nil {
		if err := h.seoRepo.SaveSWADocument(row); err != nil {
			utils.InternalError(c, "Could not save document")
			return
		}
	}

	usedDocs, usedWords := 0, 0
	if h.seoRepo != nil {
		usedDocs, _ = h.seoRepo.CountSWADocuments(userID)
		usedWords, _ = h.sumSWAWords(userID, limits)
	}
	remainingDocs := limits.DocumentsLifetime - usedDocs
	if limits.UnlimitedDocs {
		remainingDocs = -1
	} else if remainingDocs < 0 {
		remainingDocs = 0
	}
	remainingWords := limits.SmartWriterWords - usedWords
	if remainingWords < 0 {
		remainingWords = 0
	}
	recommended, wordTarget, readTarget, toneTarget := h.swaTemplateRecs(userID, row.TemplateID)
	score := contentideas.ScoreDocument(row.Title, row.Body, parseTemplateKeywords(row.Keywords, 30), recommended, wordTarget, readTarget, toneTarget)
	docs := []models.SWADocument{}
	if h.seoRepo != nil {
		docs, _ = h.seoRepo.ListSWADocuments(userID, req.ProjectID)
	}
	utils.Success(c, gin.H{
		"limits":          limits,
		"used_docs":       usedDocs,
		"remaining_docs":  remainingDocs,
		"used_words":      usedWords,
		"remaining_words": remainingWords,
		"document":        swaDocJSON(row),
		"documents":       swaDocsJSON(docs),
		"score":           score,
		"message":         "Draft saved.",
	}, nil)
}

// SWARewrite runs a Smart Writer action. Missing OpenAI is honesty, not a billed call.
func (h *SEOHandler) SWARewrite(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	var req struct {
		ProjectID   uint   `json:"project_id"`
		Action      string `json:"action"`
		Text        string `json:"text"`
		Instruction string `json:"instruction"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProjectID == 0 {
		utils.BadRequest(c, "project_id is required", "VALIDATION_ERROR")
		return
	}
	project, err := h.projectRepo.FindByIDAndUser(req.ProjectID, userID)
	if err != nil || project == nil {
		utils.NotFound(c, "Project not found")
		return
	}
	_, _, limits := h.contentIdeasPlan(userID, ptIsAdmin(c))
	action := strings.ToLower(strings.TrimSpace(req.Action))
	instruction, maxWords, bill := swaInstruction(action, req.Instruction, req.Text)
	if instruction == "" {
		utils.BadRequest(c, "action must be rephrase, simplify, expand, summarize, compose, or ask", "INVALID_ACTION")
		return
	}
	if h.openai == nil {
		utils.Success(c, gin.H{
			"available":  false,
			"configured": false,
			"action":     action,
			"text":       "",
			"billed":     0,
			"message":    "OpenAI is not connected. Set OPENAI_API_KEY. This action was not billed.",
		}, nil)
		return
	}

	usedWords, _ := h.sumSWAWords(userID, limits)
	if usedWords+bill > limits.SmartWriterWords {
		utils.Forbidden(c, "Smart Writer Words limit reached ("+itoaU(limits.SmartWriterWords)+" on "+limits.PlanLabel+").")
		return
	}

	out, err := h.openai.RewriteText(c.Request.Context(), req.Text, instruction, maxWords)
	if err != nil {
		utils.Success(c, gin.H{
			"available":  false,
			"configured": true,
			"action":     action,
			"text":       "",
			"billed":     0,
			"message":    err.Error() + " This action was not billed.",
		}, nil)
		return
	}
	if h.seoRepo != nil {
		_ = h.seoRepo.InsertSWAWordUse(userID, bill)
		usedWords += bill
	}
	remaining := limits.SmartWriterWords - usedWords
	if remaining < 0 {
		remaining = 0
	}
	utils.Success(c, gin.H{
		"available":       true,
		"configured":      true,
		"action":          action,
		"text":            out,
		"billed":          bill,
		"used_words":      usedWords,
		"remaining_words": remaining,
		"message":         "Smart Writer Words billed for this action.",
	}, nil)
}

func (h *SEOHandler) sumSWAWords(userID uint, limits contentideas.SWALimits) (int, error) {
	if h.seoRepo == nil {
		return 0, nil
	}
	var since *time.Time
	if limits.SmartWriterMonthly {
		t := startOfUTCMonth()
		since = &t
	}
	return h.seoRepo.SumSWAWords(userID, since)
}

func (h *SEOHandler) swaTemplateRecs(userID, templateID uint) (recommended []string, wordTarget, readTarget *int, toneTarget string) {
	if templateID == 0 || h.seoRepo == nil {
		return nil, nil, nil, ""
	}
	row, err := h.seoRepo.FindSEOContentTemplate(templateID, userID)
	if err != nil || row == nil || row.Payload == "" {
		return nil, nil, nil, ""
	}
	var vendor contentideas.TemplateVendor
	if json.Unmarshal([]byte(row.Payload), &vendor) != nil {
		return nil, nil, nil, ""
	}
	reports := contentideas.BuildTemplateReports(vendor, vendor.HasAnyData())
	for _, t := range reports.RelatedKeywords {
		recommended = append(recommended, t.Keyword)
	}
	if reports.RecommendedLength.Status == "ok" && reports.RecommendedLength.Value != nil {
		v := int(*reports.RecommendedLength.Value)
		wordTarget = &v
	}
	if reports.Readability.Status == "ok" && reports.Readability.Value != nil {
		v := int(*reports.Readability.Value)
		readTarget = &v
	}
	return recommended, wordTarget, readTarget, ""
}

func swaInstruction(action, extra, text string) (instruction string, maxWords, bill int) {
	n := contentideas.CountWords(text)
	if n < 1 {
		n = 1
	}
	switch action {
	case "rephrase":
		return "Rephrase this for an SEO article. Keep the meaning.", n, n
	case "simplify":
		return "Simplify this. Use shorter sentences. Keep the meaning.", n, n
	case "expand":
		return "Expand this with more detail for an SEO article.", n * 2, n * 2
	case "summarize":
		return "Summarize this in fewer words.", n, n
	case "compose":
		prompt := strings.TrimSpace(extra)
		if prompt == "" {
			prompt = "Write a short SEO paragraph."
		}
		return prompt, 100, 100
	case "ask":
		prompt := strings.TrimSpace(extra)
		if prompt == "" {
			prompt = "Answer this for an SEO editor."
		}
		if strings.TrimSpace(text) != "" {
			prompt = prompt + " Use the draft as context."
		}
		return prompt, 100, 100
	default:
		return "", 0, 0
	}
}

func swaDocJSON(row *models.SWADocument) gin.H {
	if row == nil {
		return nil
	}
	return gin.H{
		"id":          row.ID,
		"title":       row.Title,
		"body":        row.Body,
		"keywords":    row.Keywords,
		"template_id": row.TemplateID,
		"device":      row.Device,
		"updated_at":  row.UpdatedAt,
	}
}

func swaDocsJSON(rows []models.SWADocument) []gin.H {
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":         r.ID,
			"title":      r.Title,
			"keywords":   r.Keywords,
			"updated_at": r.UpdatedAt,
		})
	}
	return out
}

func itoaU(n int) string {
	return strconv.Itoa(n)
}
