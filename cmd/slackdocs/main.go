// Command slackdocs extracts Slack's Web API method, event and scope reference facts from
// docs.slack.dev into compact JSON files under specs/docs. It reads the YAML front matter and
// the argument list of each reference page's markdown source (the page URL plus ".md") and
// never executes anything it downloads. It is run by hand (make specs-docs), not by
// make generate, and its output is reviewed and committed like any other pinned spec.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	sitemapURL = "https://docs.slack.dev/sitemap.xml"
	refPrefix  = "https://docs.slack.dev/reference/"
	maxPage    = 4 << 20
)

var errStatus = errors.New("unexpected HTTP status")

func main() {
	out := flag.String("out", "specs/docs", "output directory")
	workers := flag.Int("workers", 4, "concurrent downloads")
	flag.Parse()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx := context.Background()
	if err := run(ctx, log, *out, *workers); err != nil {
		log.ErrorContext(ctx, "slackdocs failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger, out string, workers int) error {
	hc := &http.Client{Timeout: 30 * time.Second}
	sitemap, err := fetch(ctx, hc, sitemapURL)
	if err != nil {
		return err
	}
	urls := referenceURLs(string(sitemap))
	pages := download(ctx, log, hc, urls, workers)
	docs := Extract(pages)
	if err = os.MkdirAll(out, 0o750); err != nil {
		return fmt.Errorf("create %s: %w", out, err)
	}
	for name, v := range map[string]any{"methods.json": docs.Methods, "events.json": docs.Events, "scopes.json": docs.Scopes} {
		b, gerr := json.MarshalIndent(v, "", "  ")
		if gerr != nil {
			return fmt.Errorf("encode %s: %w", name, gerr)
		}
		if err = os.WriteFile(filepath.Join(out, name), append(b, '\n'), 0o600); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	log.InfoContext(ctx, "extracted", "methods", len(docs.Methods), "events", len(docs.Events), "scopes", len(docs.Scopes), "failed", len(urls)-len(pages))
	return nil
}

var locRE = regexp.MustCompile(`<loc>(https://docs\.slack\.dev/reference/(?:methods|events|scopes)/[^<]+)</loc>`)

func referenceURLs(sitemap string) []string {
	matches := locRE.FindAllStringSubmatch(sitemap, -1)
	urls := make([]string, 0, len(matches))
	for _, m := range matches {
		urls = append(urls, m[1])
	}
	slices.Sort(urls)
	return slices.Compact(urls)
}

func download(ctx context.Context, log *slog.Logger, hc *http.Client, urls []string, workers int) map[string]string {
	var (
		mu    sync.Mutex
		pages = make(map[string]string, len(urls))
		wg    sync.WaitGroup
		next  = make(chan string)
	)
	for range max(workers, 1) {
		wg.Go(func() {
			for u := range next {
				b, err := fetch(ctx, hc, u+".md")
				if err != nil {
					log.WarnContext(ctx, "skip page", "url", u, "err", err)
					continue
				}
				mu.Lock()
				pages[strings.TrimPrefix(u, refPrefix)] = string(b)
				mu.Unlock()
			}
		})
	}
	for _, u := range urls {
		next <- u
	}
	close(next)
	wg.Wait()
	return pages
}

func fetch(ctx context.Context, hc *http.Client, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", u, err)
	}
	req.Header.Set("User-Agent", "go-slack-slackdocs")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", u, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get %s: %w %d", u, errStatus, resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", u, err)
	}
	return b, nil
}
