package siteaudit

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Issue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type PageResult struct {
	URL         string  `json:"url"`
	StatusCode int     `json:"status_code"`
	Title       string  `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	H1Count     int     `json:"h1_count"`
	Issues      []Issue `json:"issues"`
}

type Report struct {
	SitemapURL string       `json:"sitemap_url"`
	CheckedAt  time.Time    `json:"checked_at"`
	PageCount  int          `json:"page_count"`
	Pages      []PageResult `json:"pages"`
}

type Auditor struct {
	Client   *http.Client
	MaxPages int
}

type sitemap struct {
	URLs []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
}

var (
	titleRE = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	descRE  = regexp.MustCompile(`(?is)<meta[^>]+name=["']description["'][^>]+content=["']([^"']*)["'][^>]*>`)
	descRE2 = regexp.MustCompile(`(?is)<meta[^>]+content=["']([^"']*)["'][^>]+name=["']description["'][^>]*>`)
	h1RE    = regexp.MustCompile(`(?is)<h1(?:\s|>)`)
)

func New() *Auditor {
	return &Auditor{Client: &http.Client{Timeout: 15 * time.Second}, MaxPages: 100}
}

// Run performs a bounded, read-only audit of URLs listed in a public XML sitemap.
func (a *Auditor) Run(ctx context.Context, sitemapURL string) (Report, error) {
	report := Report{SitemapURL: sitemapURL, CheckedAt: time.Now().UTC(), Pages: []PageResult{}}
	if a.Client == nil { a.Client = &http.Client{Timeout: 15 * time.Second} }
	limit := a.MaxPages
	if limit <= 0 { limit = 100 }
	base, err := url.Parse(sitemapURL)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return report, fmt.Errorf("invalid sitemap URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil { return report, err }
	resp, err := a.Client.Do(req)
	if err != nil { return report, fmt.Errorf("fetch sitemap: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { return report, fmt.Errorf("sitemap returned HTTP %d", resp.StatusCode) }
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil { return report, err }
	var sm sitemap
	if err := xml.Unmarshal(body, &sm); err != nil { return report, fmt.Errorf("parse sitemap: %w", err) }
	for _, entry := range sm.URLs {
		if len(report.Pages) >= limit { break }
		pageURL, err := url.Parse(strings.TrimSpace(entry.Loc))
		if err != nil || pageURL.Host == "" || pageURL.Host != base.Host || (pageURL.Scheme != "https" && pageURL.Scheme != "http") { continue }
		result := a.inspect(ctx, pageURL.String())
		report.Pages = append(report.Pages, result)
	}
	report.PageCount = len(report.Pages)
	return report, nil
}

func (a *Auditor) inspect(ctx context.Context, pageURL string) PageResult {
	result := PageResult{URL: pageURL, Issues: []Issue{}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil { result.Issues = append(result.Issues, Issue{"request_error", err.Error()}); return result }
	req.Header.Set("User-Agent", "PLUITS-Agent-SiteAudit/1.0 (+read-only; respectful crawler)")
	resp, err := a.Client.Do(req)
	if err != nil { result.Issues = append(result.Issues, Issue{"fetch_error", err.Error()}); return result }
	defer resp.Body.Close()
	result.StatusCode = resp.StatusCode
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		result.Issues = append(result.Issues, Issue{"http_status", fmt.Sprintf("Page returned HTTP %d", resp.StatusCode)})
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil { result.Issues = append(result.Issues, Issue{"read_error", err.Error()}); return result }
	html := string(body)
	if m := titleRE.FindStringSubmatch(html); len(m) > 1 { result.Title = strings.TrimSpace(stripTags(m[1])) }
	if result.Title == "" { result.Issues = append(result.Issues, Issue{"missing_title", "Page has no readable title element"}) }
	if m := descRE.FindStringSubmatch(html); len(m) > 1 { result.Description = strings.TrimSpace(m[1]) } else if m := descRE2.FindStringSubmatch(html); len(m) > 1 { result.Description = strings.TrimSpace(m[1]) }
	if result.Description == "" { result.Issues = append(result.Issues, Issue{"missing_description", "Page has no meta description"}) }
	result.H1Count = len(h1RE.FindAllStringIndex(html, -1))
	if result.H1Count == 0 { result.Issues = append(result.Issues, Issue{"missing_h1", "Page has no H1 heading"}) }
	if result.H1Count > 1 { result.Issues = append(result.Issues, Issue{"multiple_h1", fmt.Sprintf("Page has %d H1 headings", result.H1Count)}) }
	return result
}

var tagRE = regexp.MustCompile(`(?is)<[^>]+>`)
func stripTags(s string) string { return strings.Join(strings.Fields(tagRE.ReplaceAllString(s, " ")), " ") }
