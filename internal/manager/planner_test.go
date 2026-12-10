package manager

import (
	"testing"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/siteaudit"
)

func TestPlanPrioritizesAndDeduplicatesEvidence(t *testing.T) {
	at := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	report := siteaudit.Report{CheckedAt: at, Pages: []siteaudit.PageResult{
		{URL: "https://example.com/b", Issues: []siteaudit.Issue{
			{Code: "missing_description", Message: "description absent"},
			{Code: "http_status", Message: "HTTP 503"},
		}},
		{URL: "https://example.com/a", Issues: []siteaudit.Issue{
			{Code: "missing_title", Message: "title absent"},
			{Code: "missing_title", Message: "duplicate observation"},
			{Code: "unknown", Message: "ignore"},
		}},
	}}
	got := Plan(report)
	if len(got) != 3 { t.Fatalf("expected 3 unique opportunities, got %d", len(got)) }
	if got[0].Priority != 1 || got[0].Category != "reliability" { t.Fatalf("highest priority should be reliability: %#v", got[0]) }
	if got[1].Priority != 2 || got[1].PageURL != "https://example.com/a" { t.Fatalf("second item should be missing title: %#v", got[1]) }
	if !got[0].CreatedAt.Equal(at) { t.Fatalf("expected report timestamp %v, got %v", at, got[0].CreatedAt) }
	if got[0].Evidence != "HTTP 503" { t.Fatalf("evidence was not preserved: %q", got[0].Evidence) }
}

func TestPlanIsStable(t *testing.T) {
	report := siteaudit.Report{CheckedAt: time.Unix(1, 0), Pages: []siteaudit.PageResult{
		{URL: "https://example.com", Issues: []siteaudit.Issue{{Code: "missing_h1", Message: "no H1"}}},
	}}
	first, second := Plan(report), Plan(report)
	if len(first) != 1 || len(second) != 1 || first[0].ID != second[0].ID {
		t.Fatal("same evidence should produce the same opportunity ID")
	}
}
