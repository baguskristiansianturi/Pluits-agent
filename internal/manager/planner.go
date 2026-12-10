package manager

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/siteaudit"
)

// Opportunity is a deterministic, evidence-backed management recommendation.
// It deliberately avoids pretending that technical findings are traffic or revenue data.
type Opportunity struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`
	Priority    int       `json:"priority"`
	Title       string    `json:"title"`
	Reason      string    `json:"reason"`
	PageURL     string    `json:"page_url"`
	Evidence    string    `json:"evidence"`
	Confidence  string    `json:"confidence"`
	CreatedAt   time.Time `json:"created_at"`
	NeedsReview bool      `json:"needs_owner_review"`
}

// Plan converts an observed site audit into a stable, deduplicated work queue.
// Priority is an engineering heuristic, not a prediction of ranking or sales.
func Plan(report siteaudit.Report) []Opportunity {
	now := report.CheckedAt
	if now.IsZero() { now = time.Now().UTC() }
	items := make([]Opportunity, 0)
	seen := make(map[string]bool)
	for _, page := range report.Pages {
		for _, issue := range page.Issues {
			category, priority, title, reason := classify(issue.Code)
			if category == "" { continue }
			key := strings.ToLower(strings.TrimSpace(page.URL)) + "|" + issue.Code
			sum := sha256.Sum256([]byte(key))
			id := hex.EncodeToString(sum[:8])
			if seen[id] { continue }
			seen[id] = true
			items = append(items, Opportunity{
				ID: id, Category: category, Priority: priority, Title: title,
				Reason: reason, PageURL: page.URL, Evidence: issue.Message,
				Confidence: "high", CreatedAt: now.UTC(), NeedsReview: false,
			})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Priority != items[j].Priority { return items[i].Priority < items[j].Priority }
		if items[i].PageURL != items[j].PageURL { return items[i].PageURL < items[j].PageURL }
		return items[i].ID < items[j].ID
	})
	return items
}

func classify(code string) (category string, priority int, title, reason string) {
	switch code {
	case "http_status", "fetch_error":
		return "reliability", 1, "Investigate page availability", "A public page could not be fetched successfully; verify the route before changing content."
	case "missing_title":
		return "seo", 2, "Add a descriptive page title", "The page has no readable title element, weakening its identification in browser tabs and search snippets."
	case "missing_description":
		return "seo", 3, "Write a useful meta description", "The page has no meta description; prepare a concise, page-specific summary."
	case "missing_h1", "multiple_h1":
		return "content_structure", 4, "Review the main page heading", "The page heading structure needs review so its primary topic is clear and accessible."
	default:
		return "", 0, "", ""
	}
}
