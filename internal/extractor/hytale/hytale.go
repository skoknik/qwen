// Package hytale — экстрактор Hytale hytale.com (1-to-1 аналог yt_dlp/extractor/hytale.py).
package hytale

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "hytale" }

func (e *Extractor) Domains() []string {
	return []string{"hytale.com", "www.hytale.com"}
}

var reHytaleID = regexp.MustCompile(`/news/\d{4}/\d+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHytaleID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hytale"
	if m := reHytaleID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://hytale.com/api/blog/post/slug/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Hytale: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type hytalePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

var reHytaleMP4 = regexp.MustCompile(`https?://[^"'\s]+\.(?:mp4|webm)`)

// ParsePostJSON извлекает видеоклипы из JSON-статьи блога Hytale.
func ParsePostJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p hytalePost
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Hytale: %w", err)
	}
	matches := reHytaleMP4.FindAllString(p.Body, -1)
	var formats []model.Format
	for i, m := range matches {
		ext := "mp4"
		if regexp.MustCompile(`\.webm$`).MatchString(m) {
			ext = "webm"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("hytale-%d", i),
			URL:      m,
			Ext:      ext,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*10,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("видео в статье Hytale %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "Hytale " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "hytale",
		Formats:    formats,
	}, nil
}
