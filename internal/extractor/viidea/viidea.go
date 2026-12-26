// Package viidea — экстрактор Viidea / VideoLectures viidea.net (1-to-1 аналог yt_dlp/extractor/viidea.py).
package viidea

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

func (e *Extractor) Name() string { return "viidea" }

func (e *Extractor) Domains() []string {
	return []string{"viidea.net", "videolectures.net"}
}

var reViideaID = regexp.MustCompile(`^/([a-zA-Z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	m := reViideaID.FindStringSubmatch(u.Path)
	if m == nil {
		return false
	}
	switch m[1] {
	case "site", "top", "search", "about":
		return false
	}
	return true
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "viidea"
	if m := reViideaID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://%s/%s/api/lecture.json", u.Host, url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Viidea: %w", err)
	}
	return ParseLectureJSON(raw, id, u.String())
}

type viideaLecture struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseLectureJSON разбирает JSON-метаданные лекции Viidea.
func ParseLectureJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var l viideaLecture
	if err := json.Unmarshal([]byte(raw), &l); err != nil {
		return nil, fmt.Errorf("разбор JSON Viidea: %w", err)
	}
	var formats []model.Format
	if l.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "viidea-hls",
			URL:      l.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if l.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "viidea-mp4",
			URL:      l.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Viidea %s не найдены", id)
	}
	title := l.Title
	if title == "" {
		title = "Viidea " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: l.Description,
		Uploader:    l.Author,
		Duration:    l.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "viidea",
		Formats:     formats,
	}, nil
}
