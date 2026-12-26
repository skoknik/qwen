// Package safari — экстрактор O'Reilly / Safari Books Online (1-to-1 аналог yt_dlp/extractor/safari.py).
package safari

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

func (e *Extractor) Name() string { return "safari" }

func (e *Extractor) Domains() []string {
	return []string{"learning.oreilly.com", "safaribooksonline.com", "www.safaribooksonline.com"}
}

var reSafariID = regexp.MustCompile(`/videos/[^/]+/(\d+)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSafariID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	bookID, clipID := "safari", "clip"
	if m := reSafariID.FindStringSubmatch(u.Path); m != nil {
		bookID, clipID = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://learning.oreilly.com/api/v1/book/%s/chapter/%s.json", url.PathEscape(bookID), url.PathEscape(clipID))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Safari: %w", err)
	}
	return ParseClipJSON(raw, clipID, u.String())
}

type safariClip struct {
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	DurationSeconds float64 `json:"duration_seconds"`
	HLSURL          string  `json:"hls_url"`
	DownloadURL     string  `json:"download_url"`
	PosterURL       string  `json:"poster_url"`
}

// ParseClipJSON разбирает JSON-метаданные видеоурока Safari / O'Reilly.
func ParseClipJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c safariClip
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Safari: %w", err)
	}
	var formats []model.Format
	if c.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "safari-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.DownloadURL != "" {
		formats = append(formats, model.Format{
			ID:       "safari-mp4",
			URL:      c.DownloadURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Safari %s не найдены", id)
	}
	title := strings.TrimSpace(c.Title)
	if title == "" {
		title = "Safari " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.DurationSeconds,
		Thumbnail:   c.PosterURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "safari",
		Formats:     formats,
	}, nil
}
