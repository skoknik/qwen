// Package scrolller — экстрактор Scrolller scrolller.com (1-to-1 аналог yt_dlp/extractor/scrolller.py).
package scrolller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "scrolller" }

func (e *Extractor) Domains() []string {
	return []string{"scrolller.com", "www.scrolller.com"}
}

var reScrolllerSlug = regexp.MustCompile(`/(?:r/[^/]+/)?([A-Za-z0-9_-]{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Path != "" && u.Path != "/" && !strings.HasPrefix(u.Path, "/login") && reScrolllerSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "scrolller"
	if m := reScrolllerSlug.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.scrolller.com/api/v2/item/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Scrolller: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type scrolllerItem struct {
	Title        string `json:"title"`
	Subreddit    string `json:"subredditTitle"`
	MediaSources []struct {
		URL    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"mediaSources"`
}

// ParseItemJSON разбирает JSON-метаданные медиафайла Scrolller.
func ParseItemJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var item scrolllerItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, fmt.Errorf("разбор JSON Scrolller: %w", err)
	}
	var formats []model.Format
	for i, ms := range item.MediaSources {
		if strings.TrimSpace(ms.URL) == "" {
			continue
		}
		ext := "mp4"
		if strings.Contains(ms.URL, ".webm") {
			ext = "webm"
		}
		q := ms.Height
		if q == 0 {
			q = 720 - i*100
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("scrolller-%d", i+1),
			URL:      ms.URL,
			Ext:      ext,
			Width:    ms.Width,
			Height:   ms.Height,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Scrolller %s не найдены", id)
	}
	title := strings.TrimSpace(item.Title)
	if title == "" {
		title = "Scrolller " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   item.Subreddit,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "scrolller",
		Formats:    formats,
	}, nil
}
