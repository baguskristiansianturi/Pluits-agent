package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/baguskristiansianturi/Pluits-agent/internal/siteaudit"
)

func main() {
	sitemap := flag.String("sitemap", "https://baguskristiansianturi.github.io/bali-trans/sitemap.xml", "public XML sitemap URL")
	out := flag.String("out", "data/audits", "directory for locally stored audit reports")
	interval := flag.Duration("interval", 30*time.Minute, "time between complete audit cycles")
	maxPages := flag.Int("max-pages", 100, "maximum pages inspected per cycle")
	once := flag.Bool("once", false, "run one cycle and exit")
	flag.Parse()
	if v := os.Getenv("PLUITS_AUDIT_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 { *interval = d }
	}
	if v := os.Getenv("PLUITS_AUDIT_MAX_PAGES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 { *maxPages = n }
	}
	if *interval <= 0 || *maxPages <= 0 { log.Fatal("interval and max-pages must be positive") }
	if *sitemap == "" { log.Fatal("sitemap URL is required") }

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	auditor := siteaudit.New()
	auditor.MaxPages = *maxPages
	log.Printf("PLUITS Agent local site auditor started; sitemap=%s interval=%s max_pages=%d", *sitemap, *interval, *maxPages)
	for cycle := 1; ; cycle++ {
		started := time.Now()
		cycleCtx, cancel := context.WithTimeout(ctx, 20*time.Minute)
		report, err := auditor.Run(cycleCtx, *sitemap)
		cancel()
		if err != nil {
			log.Printf("cycle %d failed: %v", cycle, err)
		} else if err := saveReport(*out, report); err != nil {
			log.Printf("cycle %d report save failed: %v", cycle, err)
		} else {
			issues := 0
			for _, page := range report.Pages { issues += len(page.Issues) }
			log.Printf("cycle %d complete: pages=%d findings=%d elapsed=%s", cycle, report.PageCount, issues, time.Since(started).Round(time.Second))
		}
		if *once { if err != nil { os.Exit(1) }; return }
		timer := time.NewTimer(*interval)
		select {
		case <-ctx.Done():
			if !timer.Stop() { <-timer.C }
			log.Print("PLUITS Agent local site auditor stopped")
			return
		case <-timer.C:
		}
	}
}

func saveReport(dir string, report siteaudit.Report) error {
	if err := os.MkdirAll(dir, 0755); err != nil { return err }
	name := "site-audit-" + report.CheckedAt.UTC().Format("20060102T150405Z") + ".json"
	path := filepath.Join(dir, name)
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil { return err }
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil { f.Close(); os.Remove(tmp); return err }
	if err := f.Close(); err != nil { os.Remove(tmp); return err }
	return os.Rename(tmp, path)
}
