package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/manager"
	"github.com/baguskristiansianturi/Pluits-agent/internal/siteaudit"
)

type Cycle struct {
	StartedAt     time.Time                 `json:"started_at"`
	FinishedAt    time.Time                 `json:"finished_at"`
	Report        siteaudit.Report          `json:"site_audit"`
	Opportunities []manager.Opportunity     `json:"opportunities"`
}

func main() {
	sitemap := env("BALI_TRANS_SITEMAP", "https://baguskristiansianturi.github.io/bali-trans/sitemap.xml")
	dataDir := env("PLUITS_MANAGER_DATA_DIR", "/data/manager")
	interval := durationEnv("PLUITS_MANAGER_INTERVAL", 30*time.Minute)
	maxPages := intEnv("PLUITS_MANAGER_MAX_PAGES", 15)
	if interval < time.Minute {
		log.Fatal("PLUITS_MANAGER_INTERVAL must be at least 1m")
	}
	if maxPages < 1 || maxPages > 30 {
		log.Fatal("PLUITS_MANAGER_MAX_PAGES must be between 1 and 30 on the free worker profile")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	auditor := siteaudit.New()
	auditor.MaxPages = maxPages
	log.Printf("PLUITS Agent manager worker starting: sitemap=%s interval=%s max_pages=%d data_dir=%s", sitemap, interval, maxPages, dataDir)

	for cycleNo := 1; ; cycleNo++ {
		started := time.Now().UTC()
		cycleCtx, cancel := context.WithTimeout(ctx, 20*time.Minute)
		report, err := auditor.Run(cycleCtx, sitemap)
		cancel()

		if err != nil {
			log.Printf("cycle=%d result=failed error=%q", cycleNo, err.Error())
		} else {
			opportunities := manager.Plan(report)
			cycle := Cycle{
				StartedAt: started, FinishedAt: time.Now().UTC(),
				Report: report, Opportunities: opportunities,
			}
			if err := saveCycle(dataDir, cycle); err != nil {
				log.Printf("cycle=%d result=save_failed error=%q", cycleNo, err.Error())
			} else {
				log.Printf("cycle=%d result=completed pages=%d opportunities=%d elapsed=%s", cycleNo, report.PageCount, len(opportunities), time.Since(started).Round(time.Second))
			}
		}

		if ctx.Err() != nil {
			log.Print("PLUITS Agent manager worker stopped cleanly")
			return
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			log.Print("PLUITS Agent manager worker stopped cleanly")
			return
		case <-timer.C:
		}
	}
}

func saveCycle(dir string, cycle Cycle) error {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cycle, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, byte(10))

	stamp := cycle.FinishedAt.UTC().Format("20060102T150405Z")
	archivePath := filepath.Join(dir, "cycle-"+stamp+".json")
	if err := writeAtomic(archivePath, data, 0640); err != nil {
		return err
	}
	if err := writeAtomic(filepath.Join(dir, "latest.json"), data, 0640); err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	cutoff := time.Now().Add(-14 * 24 * time.Hour)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "cycle-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
	return nil
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Fatalf("%s: %v", key, err)
	}
	return duration
}

func intEnv(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		log.Fatalf("%s: %v", key, err)
	}
	return number
}
