// Package googlesearch — экстрактор поиска Google Video gvsearch: (1-to-1 аналог yt_dlp/extractor/googlesearch.py).
package googlesearch

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "googlesearch" }

func (e *Extractor) Domains() []string {
	return []string{"google.com", "www.google.com"}
}

var (
	reGVSearch = regexp.MustCompile(`^gvsearch(\d+|all)?:(.+)$`)
	reResultURL = regexp.MustCompile(`href="/url\?q=(https?://[^&"]+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	if reGVSearch.MatchString(u.String()) {
		return true
	}
	return strings.HasPrefix(u.Path, "/search") && u.Query().Get("tbm") == "vid"
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	query, limit := ParseQuery(u.String())
	if query == "" {
		query = u.Query().Get("q")
	}
	searchURL := fmt.Sprintf("https://www.google.com/search?tbm=vid&q=%s", url.QueryEscape(query))
	html, err := extractor.DownloadWebpage(ctx, searchURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GoogleSearch: %w", err)
	}
	return ParseSearchHTML(html, query, limit, searchURL)
}

// ParseQuery извлекает запрос и лимит результатов из строки gvsearchN:query.
func ParseQuery(raw string) (string, int) {
	m := reGVSearch.FindStringSubmatch(raw)
	if m == nil {
		return "", 1
	}
	limit := 1
	if m[1] == "all" {
		limit = 20
	} else if m[1] != "" {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			limit = n
		}
	}
	return strings.TrimSpace(m[2]), limit
}

// ParseSearchHTML разбирает выдачу Google Video Search.
func ParseSearchHTML(html, query string, limit int, pageURL string) (*model.VideoInfo, error) {
	matches := reResultURL.FindAllStringSubmatch(html, limit)
	var formats []model.Format
	for i, m := range matches {
		decoded, err := url.QueryUnescape(m[1])
		if err != nil || decoded == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("gvsearch-%d", i+1),
			URL:      decoded,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 - i*10,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("результаты gvsearch по запросу %q не найдены", query)
	}
	return &model.VideoInfo{
		ID:         query,
		Title:      "Google Video Search: " + query,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "googlesearch",
		Formats:    formats,
	}, nil
}
