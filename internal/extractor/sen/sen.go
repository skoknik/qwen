// Package sen — экстрактор SEN Australia Sports Radio sen.com.au (1-to-1 аналог yt_dlp/extractor/sen.py).
package sen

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

func (e *Extractor) Name() string { return "sen" }

func (e *Extractor) Domains() []string {
	return []string{"sen.com.au", "www.sen.com.au"}
}

var reSENPath = regexp.MustCompile(`/programs/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSENPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "sen"
	if m := reSENPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.sen.com.au/api/programs/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SEN: %w", err)
	}
	return ParseProgramJSON(raw, slug, u.String())
}

type senProgram struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	AudioURL    string  `json:"audio_url"`
	HLS         string  `json:"hls"`
}

// ParseProgramJSON разбирает JSON-метаданные выпуска SEN Australia.
func ParseProgramJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var p senProgram
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON SEN: %w", err)
	}
	id := slug
	if p.ID != "" {
		id = p.ID
	}
	var formats []model.Format
	if p.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "sen-hls",
			URL:      p.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if p.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "sen-mp3",
			URL:      p.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  10192,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки SEN %s не найдены", id)
	}
	title := p.Title
	if title == "" {
		title = "SEN " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Description,
		Duration:    p.Duration,
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sen",
		Formats:     formats,
	}, nil
}
