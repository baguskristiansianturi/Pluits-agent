package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/manager"
	"github.com/baguskristiansianturi/Pluits-agent/internal/siteaudit"
)

func TestSaveCycleWritesLatestAndArchive(t *testing.T) {
	dir := t.TempDir()
	cycle := Cycle{
		StartedAt: time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 12, 11, 1, 1, 0, 0, time.UTC),
		Report: siteaudit.Report{PageCount: 1},
		Opportunities: []manager.Opportunity{{ID: "test-1", Title: "Test opportunity"}},
	}
	if err := saveCycle(dir, cycle); err != nil {
		t.Fatalf("saveCycle() error = %v", err)
	}
	for _, name := range []string{"latest.json", "cycle-20261211T010100Z.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		var got Cycle
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		if got.Report.PageCount != 1 || len(got.Opportunities) != 1 {
			t.Fatalf("unexpected saved cycle in %s: %+v", name, got)
		}
	}
}

func TestSaveCycleReplacesLatestAtomically(t *testing.T) {
	dir := t.TempDir()
	first := Cycle{FinishedAt: time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)}
	second := Cycle{FinishedAt: time.Date(2026, 12, 11, 2, 0, 0, 0, time.UTC)}
	if err := saveCycle(dir, first); err != nil {
		t.Fatal(err)
	}
	if err := saveCycle(dir, second); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got Cycle
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !got.FinishedAt.Equal(second.FinishedAt) {
		t.Fatalf("latest timestamp = %s, want %s", got.FinishedAt, second.FinishedAt)
	}
}
